package sysuser_test

import (
	"strings"
	"testing"

	sysauth "admin/internal/sys_auth"
	sysuser "admin/internal/sys_user"
	"pkg/validator"
)

func TestNewUserContacts(t *testing.T) {
	for _, tt := range []struct {
		name, email, phone string
		valid              bool
	}{
		{"missing phone", "new@example.com", "", false},
		{"both", "new@example.com", "13800138000", true},
		{"missing email", "", "13800138000", false},
		{"whitespace", "   ", "13800138000", false},
		{"invalid email", "invalid", "13800138000", false},
		{"long email", strings.Repeat("a", 39) + "@example.com", "13800138000", false},
		{"invalid phone", "new@example.com", "123", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			register := sysauth.RegisterReq{
				UserName: "example", Password: "sample-password", Email: tt.email, Phone: tt.phone,
			}
			add := sysuser.AddReq{
				UserName: "example", NickName: "Example", Password: "sample-password",
				Sex: 1, Status: 1, Email: tt.email, Phone: tt.phone,
			}
			for _, req := range []any{register, add} {
				if err := validator.Struct(req); (err == nil) != tt.valid {
					t.Errorf("%T: expected valid=%t, got error %v", req, tt.valid, err)
				}
			}
		})
	}
}

func TestAddUserPhoneArea(t *testing.T) {
	req := sysuser.AddReq{
		UserName: "example", NickName: "Example", Password: "sample-password",
		Sex: 1, Status: 1, Email: "new@example.com", Phone: "2025550123",
	}
	for _, area := range []string{"", "+86", "86", "+1"} {
		req.PhoneArea = area
		if err := validator.Struct(req); (err == nil) != (area == "+1") {
			t.Errorf("unexpected phone validation for area %q: %v", area, err)
		}
	}
}

func TestEditUserWithoutPhone(t *testing.T) {
	req := sysuser.EditReq{
		Id: "1", UserName: "example", NickName: "Example", Sex: 1, Status: 1, Email: "new@example.com",
	}
	if err := validator.Struct(req); err != nil {
		t.Fatal(err)
	}
}
