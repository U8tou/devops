package sms

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"pkg/conf"
	"strings"
	"testing"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestTwilio(t *testing.T) {
	cfg := conf.SMSConf{Provider: "twilio", AccountSID: "AC" + strings.Repeat("a", 32), AuthToken: "example", From: "+12025550123"}
	s, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	active, capable := true, true
	sent := false
	s.client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		id, token, ok := r.BasicAuth()
		if !ok || id != cfg.AccountSID || token != cfg.AuthToken {
			t.Fatal("invalid credentials")
		}
		var body string
		switch {
		case strings.HasSuffix(r.URL.Path, "/Messages.json"):
			if r.Method != "POST" || r.FormValue("To") != "+8613800138000" || r.FormValue("Body") != "sample" || r.FormValue("From") != cfg.From {
				t.Fatal("unexpected send")
			}
			sent = true
			body = `{"sid":"SM123","status":"queued"}`
		case strings.HasSuffix(r.URL.Path, "/IncomingPhoneNumbers.json"):
			if r.Method != "GET" || r.URL.Query().Get("PhoneNumber") != cfg.From {
				t.Fatal("wrong number lookup")
			}
			body = fmt.Sprintf(`{"incoming_phone_numbers":[{"phone_number":"%s","capabilities":{"sms":%t}}]}`, cfg.From, capable)
		default:
			status := "active"
			if !active {
				status = "suspended"
			}
			body = fmt.Sprintf(`{"sid":"%s","status":"%s"}`, cfg.AccountSID, status)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	ctx := context.Background()
	if err = s.Check(ctx); err != nil || sent {
		t.Fatal("startup must only check", err)
	}
	capable = false
	if s.Check(ctx) == nil {
		t.Fatal("missing SMS capability")
	}
	active = false
	if s.Check(ctx) == nil {
		t.Fatal("suspended account accepted")
	}
	if err = s.Send(ctx, "+8613800138000", "", "sample"); err != nil || !sent {
		t.Fatal(err)
	}
}
