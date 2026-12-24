// Package email 提供经 TLS 认证的 SMTP 发信和启动自检。
package email

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"net/url"
	"pkg/conf"
	"strconv"
	"strings"
	"time"
)

type Sender struct {
	cfg       conf.SMTPConf
	tlsConfig *tls.Config
	proxyURL  *url.URL
}

func New(cfg conf.SMTPConf) (*Sender, error) {
	if cfg.Host == "" || cfg.Port < 1 || cfg.Port > 65535 || cfg.Username == "" || cfg.Password == "" {
		return nil, errors.New("email.smtp 缺少有效的主机、端口、用户名或授权码")
	}
	if cfg.UseTLS == cfg.UseSTARTTLS {
		return nil, errors.New("email.smtp 必须且只能启用 use_tls 或 use_starttls 之一")
	}
	if cfg.From == "" {
		cfg.From = cfg.Username
	}
	if !validAddress(cfg.From) {
		return nil, errors.New("email.smtp.from 必须是有效邮箱")
	}
	var proxyURL *url.URL
	if strings.TrimSpace(cfg.Proxy) != "" {
		parsed, err := url.Parse(strings.TrimSpace(cfg.Proxy))
		if err != nil || parsed.Hostname() == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Path != "" && parsed.Path != "/" || parsed.RawQuery != "" || parsed.Fragment != "" {
			return nil, errors.New("email.smtp.proxy 必须是有效的 HTTP 或 HTTPS 代理 URL")
		}
		if port := parsed.Port(); port != "" {
			portNumber, err := strconv.Atoi(port)
			if err != nil || portNumber < 1 || portNumber > 65535 {
				return nil, errors.New("email.smtp.proxy 端口无效")
			}
		}
		proxyURL = parsed
	}
	return &Sender{cfg: cfg, tlsConfig: &tls.Config{ServerName: cfg.Host, MinVersion: tls.VersionTLS12}, proxyURL: proxyURL}, nil
}

func validAddress(s string) bool {
	a, err := mail.ParseAddress(s)
	return err == nil && a.Address == s && !strings.ContainsAny(s, "\r\n")
}

// Check 完成认证和信封发件人检查后撤销事务，不投递测试邮件。
func (s *Sender) Check(ctx context.Context) error {
	return s.session(ctx, func(c *smtp.Client) error { return c.Reset() })
}

func (s *Sender) Send(ctx context.Context, to, subject, body string) error {
	if !validAddress(to) || strings.ContainsAny(subject, "\r\n") {
		return errors.New("邮件收件人或主题无效")
	}
	return s.session(ctx, func(c *smtp.Client) error {
		if err := c.Rcpt(to); err != nil {
			return err
		}
		w, err := c.Data()
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(w, "From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n%s\r\n", s.cfg.From, to, mime.BEncoding.Encode("UTF-8", subject), time.Now().Format(time.RFC1123Z), body)
		if err != nil {
			return err
		}
		return w.Close()
	})
}

func (s *Sender) session(ctx context.Context, fn func(*smtp.Client) error) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cfg := s.cfg
	addr := net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
	conn, err := s.dial(ctx, addr)
	if err != nil {
		return fmt.Errorf("SMTP 连接失败: %w", err)
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	deadline, _ := ctx.Deadline()
	if err = conn.SetDeadline(deadline); err != nil {
		return err
	}
	var transport net.Conn = conn
	if cfg.UseTLS {
		transport = tls.Client(conn, s.tlsConfig)
	}
	client, err := smtp.NewClient(transport, cfg.Host)
	if err != nil {
		return fmt.Errorf("SMTP 握手失败: %w", err)
	}
	defer client.Close()
	if cfg.UseSTARTTLS {
		if err = client.StartTLS(s.tlsConfig); err != nil {
			return fmt.Errorf("SMTP STARTTLS 失败: %w", err)
		}
	}
	ok, methods := client.Extension("AUTH")
	if !ok {
		return errors.New("SMTP 不支持认证")
	}
	auth := smtp.PlainAuth("", cfg.Username, cfg.Password, cfg.Host)
	methods = " " + strings.ToUpper(methods) + " "
	if !strings.Contains(methods, " PLAIN ") && strings.Contains(methods, " LOGIN ") {
		auth = &loginAuth{user: cfg.Username, password: cfg.Password}
	}
	if err = client.Auth(auth); err != nil {
		return fmt.Errorf("SMTP 认证被邮件服务器拒绝，请检查用户名和授权码: %w", err)
	}
	if err = client.Mail(cfg.From); err != nil {
		return errors.New("SMTP 拒绝发件人，请检查 email.smtp.from")
	}
	if err = fn(client); err != nil {
		return err
	}
	_ = client.Quit()
	return nil
}

// dial 通过可选的 HTTP CONNECT 代理建立原始 SMTP 通道，后续认证仍只在 TLS 内进行。
func (s *Sender) dial(ctx context.Context, addr string) (net.Conn, error) {
	dialer := &net.Dialer{}
	if s.proxyURL == nil {
		return dialer.DialContext(ctx, "tcp", addr)
	}

	proxyAddr := s.proxyURL.Host
	if s.proxyURL.Port() == "" {
		if s.proxyURL.Scheme == "https" {
			proxyAddr = net.JoinHostPort(s.proxyURL.Hostname(), "443")
		} else {
			proxyAddr = net.JoinHostPort(s.proxyURL.Hostname(), "80")
		}
	}
	conn, err := dialer.DialContext(ctx, "tcp", proxyAddr)
	if err != nil {
		return nil, fmt.Errorf("代理连接失败: %w", err)
	}
	if deadline, ok := ctx.Deadline(); ok {
		if err := conn.SetDeadline(deadline); err != nil {
			_ = conn.Close()
			return nil, fmt.Errorf("设置代理连接超时失败: %w", err)
		}
	}
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	closeOnError := true
	defer func() {
		if closeOnError {
			_ = conn.Close()
		}
	}()

	if s.proxyURL.Scheme == "https" {
		proxyTLS := &tls.Config{ServerName: s.proxyURL.Hostname(), MinVersion: tls.VersionTLS12}
		tlsConn := tls.Client(conn, proxyTLS)
		if err := tlsConn.HandshakeContext(ctx); err != nil {
			return nil, fmt.Errorf("HTTPS 代理 TLS 握手失败: %w", err)
		}
		conn = tlsConn
	}

	req := &http.Request{
		Method: http.MethodConnect,
		URL:    &url.URL{Opaque: addr},
		Host:   addr,
		Header: make(http.Header),
	}
	if s.proxyURL.User != nil {
		password, _ := s.proxyURL.User.Password()
		token := base64.StdEncoding.EncodeToString([]byte(s.proxyURL.User.Username() + ":" + password))
		req.Header.Set("Proxy-Authorization", "Basic "+token)
	}
	if err := req.Write(conn); err != nil {
		return nil, fmt.Errorf("代理 CONNECT 请求失败: %w", err)
	}
	response, err := http.ReadResponse(bufio.NewReader(conn), req)
	if err != nil {
		return nil, fmt.Errorf("代理 CONNECT 响应失败: %w", err)
	}
	if response.StatusCode != http.StatusOK {
		if response.Body != nil {
			_ = response.Body.Close()
		}
		return nil, fmt.Errorf("代理拒绝 SMTP CONNECT 请求: %s", response.Status)
	}
	closeOnError = false
	return conn, nil
}

// 部分 SMTP 服务只提供 LOGIN。只在已验证的 TLS 连接上使用。
type loginAuth struct {
	user, password string
	step           int
}

func (a *loginAuth) Start(server *smtp.ServerInfo) (string, []byte, error) {
	if !server.TLS {
		return "", nil, errors.New("SMTP LOGIN 需要 TLS")
	}
	return "LOGIN", nil, nil
}
func (a *loginAuth) Next(_ []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	a.step++
	switch a.step {
	case 1:
		return []byte(a.user), nil
	case 2:
		return []byte(a.password), nil
	default:
		return nil, errors.New("无效的 SMTP LOGIN 响应")
	}
}
