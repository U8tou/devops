// Package sms 提供 Twilio 短信发送和账号、发信号码检查。
package sms

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"pkg/conf"
	"regexp"
	"strings"
	"time"
)

var (
	sidPattern    = regexp.MustCompile("^AC[0-9a-fA-F]{32}$")
	numberPattern = regexp.MustCompile("^[+][1-9][0-9]{6,14}$")
)

type Sender struct {
	cfg    conf.SMSConf
	client *http.Client
}

func New(cfg conf.SMSConf) (*Sender, error) {
	if !strings.EqualFold(cfg.Provider, "twilio") {
		return nil, errors.New("sms.provider 仅支持 twilio")
	}
	if !sidPattern.MatchString(cfg.AccountSID) || cfg.AuthToken == "" || !numberPattern.MatchString(cfg.From) {
		return nil, errors.New("请检查 sms.account_sid、auth_token 和国际格式的 from 号码")
	}
	return &Sender{cfg: cfg, client: &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

// Check 查询账号及所配号码的 SMS 能力，不触发计费短信。
func (s *Sender) Check(ctx context.Context) error {
	var account struct {
		Status string
		SID    string
	}
	if err := s.request(ctx, ".json", nil, &account); err != nil {
		return err
	}
	if account.SID != s.cfg.AccountSID || account.Status != "active" {
		return errors.New("Twilio 账号不可用")
	}
	var list struct {
		Numbers []struct {
			Phone        string `json:"phone_number"`
			Capabilities struct{ SMS bool }
		} `json:"incoming_phone_numbers"`
	}
	if err := s.request(ctx, "/IncomingPhoneNumbers.json?PhoneNumber="+url.QueryEscape(s.cfg.From)+"&PageSize=1", nil, &list); err != nil {
		return err
	}
	for _, n := range list.Numbers {
		if n.Phone == s.cfg.From && n.Capabilities.SMS {
			return nil
		}
	}
	return errors.New("Twilio 发信号码未绑定此账号或不支持短信")
}

func (s *Sender) Send(ctx context.Context, to, _, body string) error {
	if !numberPattern.MatchString(to) {
		return errors.New("短信收件人必须为国际格式号码")
	}
	var result struct{ SID, Status string }
	if err := s.request(ctx, "/Messages.json", url.Values{"From": {s.cfg.From}, "To": {to}, "Body": {body}}, &result); err != nil {
		return err
	}
	if result.SID == "" || result.Status == "failed" || result.Status == "undelivered" || result.Status == "canceled" {
		return errors.New("Twilio 未接受短信")
	}
	return nil
}

func (s *Sender) request(ctx context.Context, path string, form url.Values, out any) error {
	method := http.MethodGet
	var body io.Reader
	if form != nil {
		method = http.MethodPost
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, "https://api.twilio.com/2010-04-01/Accounts/"+s.cfg.AccountSID+path, body)
	if err != nil {
		return err
	}
	req.SetBasicAuth(s.cfg.AccountSID, s.cfg.AuthToken)
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return errors.New("Twilio 连接失败，请检查网络和 TLS")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("Twilio 请求失败 (HTTP %d)", resp.StatusCode)
	}
	if err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(out); err != nil {
		return errors.New("Twilio 响应格式无效")
	}
	return nil
}
