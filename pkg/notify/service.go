// Package notify 提供注册和找回密码共用的通知渠道、限流及一次性验证码。
package notify

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"pkg/conf"
	"pkg/notify/email"
	"pkg/notify/sms"

	"github.com/redis/go-redis/v9"
)

const (
	None        = "none"
	Email       = "email"
	SMS         = "sms"
	Register    = "register"
	Reset       = "reset"
	Lifetime    = 5 * time.Minute
	Cooldown    = time.Minute
	maxAttempts = 5
)

var (
	ErrDisabled    = errors.New("未启用验证码认证")
	ErrInvalid     = errors.New("验证码错误或已过期，请重新获取")
	ErrLimited     = errors.New("验证码发送过于频繁，请稍后再试")
	ErrUnavailable = errors.New("验证码服务暂不可用，请稍后再试")
)

type Sender interface {
	Check(context.Context) error
	Send(ctx context.Context, to, subject, body string) error
}

type Service struct {
	mode   string
	sender Sender
	store  *codeStore
}

// Open 在服务开始监听前完成检查。未配置时兼容旧配置，未知值不能降级为 none。
func Open(ctx context.Context, cfg conf.AuthConf, mail conf.EmailConf, text conf.SMSConf, client *redis.Client) (*Service, error) {
	mode := strings.ToLower(strings.TrimSpace(cfg.Notify))
	var sender Sender
	var err error
	switch mode {
	case "", None:
		return &Service{mode: None}, nil
	case Email:
		sender, err = email.New(mail.SMTP)
	case SMS:
		sender, err = sms.New(text)
	default:
		return nil, errors.New("auth.notify 仅支持 none、email 或 sms")
	}
	if err != nil {
		return nil, err
	}
	return New(ctx, mode, sender, cfg.KeyPrefix, client)
}

// New 允许接入其他邮件或短信供应商。
func New(ctx context.Context, mode string, sender Sender, prefix string, client *redis.Client) (*Service, error) {
	if (mode != Email && mode != SMS) || sender == nil {
		return nil, ErrDisabled
	}
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	if err := sender.Check(ctx); err != nil {
		return nil, fmt.Errorf("%s 通知自检失败: %w", mode, err)
	}
	return &Service{mode: mode, sender: sender, store: newCodeStore(prefix, client)}, nil
}

func (s *Service) Mode() string { return s.mode }

// Challenge 将验证码限定在特定用途、接收地址和账号。重置时 Subject 还应关联账号当前状态。
type Challenge struct {
	Purpose   string
	Recipient string
	Subject   string
}

func digest(parts ...string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(parts, "\x00"))))
}

func (s *Service) key(c Challenge) string {
	return digest(s.mode, c.Purpose, c.Recipient, c.Subject)
}

// Send 对找回密码时不匹配的账号使用空 Subject，同样限流，但不投递也不签发验证码。
func (s *Service) Send(ctx context.Context, c Challenge, ip string) error {
	if s.mode == None {
		return ErrDisabled
	}
	if c.Recipient == "" || (c.Purpose != Register && c.Purpose != Reset) {
		return ErrInvalid
	}
	if err := s.store.reserve(ctx, digest(s.mode, strings.ToLower(c.Recipient)), digest(ip)); err != nil {
		return err
	}
	if c.Subject == "" {
		return nil
	}
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return ErrUnavailable
	}
	code := fmt.Sprintf("%06d", n.Int64())
	action := "注册账号"
	if c.Purpose == Reset {
		action = "重置密码"
	}
	body := fmt.Sprintf("【项目管理平台】%s验证码为 %s，%d 分钟内有效。请勿向他人透露。", action, code, int(Lifetime.Minutes()))
	if err = s.sender.Send(ctx, c.Recipient, action+"验证码", body); err != nil {
		return ErrUnavailable
	}
	key := s.key(c)
	return s.store.put(ctx, key, digest(key, code))
}

// Verify 校验成功时原子地消费验证码，失败次数超限时提前作废。
func (s *Service) Verify(ctx context.Context, c Challenge, code string) error {
	if s.mode == None {
		return ErrDisabled
	}
	if c.Subject == "" || c.Recipient == "" || len(code) != 6 {
		return ErrInvalid
	}
	key := s.key(c)
	return s.store.consume(ctx, key, digest(key, code))
}
