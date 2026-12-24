package auth

import (
	"context"
	"fmt"
	"image/color"
	"strings"
	"time"

	"github.com/jaevor/go-nanoid"
	"github.com/mojocn/base64Captcha"
)

const (
	captchaTTL = 60 * time.Second
	// LoginCaptchaLength is the number of characters in the login image captcha.
	LoginCaptchaLength = 4
)

type CaptchaInfo struct {
	Id    string `json:"id"`
	Image string `json:"image"`
}

type captchaStore struct {
	auth *AuthOpt
	ctx  context.Context
}

func (s captchaStore) Set(id string, value string) error {
	if s.auth == nil {
		return fmt.Errorf("auth is not initialized")
	}
	return s.auth.setCodeValue(s.ctx, id, value)
}

func (s captchaStore) Get(id string, clear bool) string {
	if s.auth == nil {
		return ""
	}
	return s.auth.getCodeValue(s.ctx, id, clear)
}

func (s captchaStore) Verify(id string, answer string, clear bool) bool {
	value := strings.TrimSpace(s.Get(id, clear))
	answer = strings.TrimSpace(answer)
	return value != "" && strings.EqualFold(value, answer)
}

// SetCode creates a high-interference image captcha and stores the answer.
func (m *AuthOpt) SetCode(ctx context.Context) (*CaptchaInfo, error) {
	driver := newCaptchaDriver()
	captcha := base64Captcha.NewCaptcha(driver, captchaStore{auth: m, ctx: ctx})

	id, image, _, err := captcha.Generate()
	if err != nil {
		return nil, fmt.Errorf("build captcha failed: %w", err)
	}
	return &CaptchaInfo{Id: id, Image: image}, nil
}

func newCaptchaDriver() *base64Captcha.DriverString {
	return base64Captcha.NewDriverString(
		64,
		220,
		60,
		base64Captcha.OptionShowHollowLine|base64Captcha.OptionShowSlimeLine|base64Captcha.OptionShowSineLine,
		LoginCaptchaLength,
		"23456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnpqrstuvwxyz",
		&color.RGBA{R: 246, G: 248, B: 252, A: 255},
		nil,
		[]string{"RitaSmith.ttf", "actionj.ttf", "chromohv.ttf"},
	)
}

// SetCodeValue stores a caller-generated challenge and returns its opaque ID.
func (m *AuthOpt) SetCodeValue(ctx context.Context, code string) (string, error) {
	makeID, err := nanoid.CustomASCII("0123456789", 6)
	if err != nil {
		return "", fmt.Errorf("build captcha ID: %w", err)
	}
	id := makeID()
	if err := m.setCodeValue(ctx, id, code); err != nil {
		return "", fmt.Errorf("store captcha: %w", err)
	}
	return id, nil
}

// CheckCode validates a captcha answer and deletes it to prevent replay.
func (m *AuthOpt) CheckCode(ctx context.Context, id string, code string) bool {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(code) == "" {
		return false
	}
	return captchaStore{auth: m, ctx: ctx}.Verify(id, code, true)
}

func (m *AuthOpt) setCodeValue(ctx context.Context, id string, code string) error {
	codeKey := m.codeKey(id)
	if m.rds != nil {
		return m.rds.SetEx(ctx, codeKey, code, captchaTTL).Err()
	}
	return m.cac.Add(codeKey, code, captchaTTL)
}

func (m *AuthOpt) getCodeValue(ctx context.Context, id string, clear bool) string {
	codeKey := m.codeKey(id)
	if m.rds != nil {
		if clear {
			code, err := m.rds.GetDel(ctx, codeKey).Result()
			if err != nil {
				return ""
			}
			return code
		}
		code, err := m.rds.Get(ctx, codeKey).Result()
		if err != nil {
			return ""
		}
		return code
	}

	code, ok := m.cac.Get(codeKey)
	if !ok {
		return ""
	}
	if clear {
		m.cac.Delete(codeKey)
	}
	value, ok := code.(string)
	if !ok {
		return ""
	}
	return value
}

func (m *AuthOpt) codeKey(id string) string {
	return m.keyPrefix + ":loginCode:" + id
}
