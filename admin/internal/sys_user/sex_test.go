package sysuser

import (
	"pkg/validator"
	"testing"
)

func TestOptionalSex(t *testing.T) {
	for _, req := range []any{AddReq{}, EditReq{}} {
		if err := validator.DefaultValidator.StructPartial(req, "Sex"); err != nil {
			t.Errorf("%T rejected omitted sex: %v", req, err)
		}
	}
	for _, req := range []any{AddReq{Sex: 4}, EditReq{Sex: 4}} {
		if err := validator.DefaultValidator.StructPartial(req, "Sex"); err == nil {
			t.Errorf("%T accepted invalid sex", req)
		}
	}
}

func TestResolveSex(t *testing.T) {
	for _, tc := range []struct{ requested, current, want int8 }{
		{0, 0, 3},
		{0, 1, 1},
		{0, 2, 2},
		{0, 3, 3},
		{1, 0, 1},
		{2, 1, 2},
		{3, 2, 3},
	} {
		if got := resolveSex(tc.requested, tc.current); got != tc.want {
			t.Errorf("resolveSex(%d, %d) = %d, want %d", tc.requested, tc.current, got, tc.want)
		}
	}
}
