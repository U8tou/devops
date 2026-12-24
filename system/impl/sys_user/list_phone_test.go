package sysuser

import (
	"context"
	"slices"
	"system/model"
	"testing"

	"xorm.io/xorm"
)

func TestListPhoneArea(t *testing.T) {
	engine, err := xorm.NewEngine("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer engine.Close()
	engine.SetMaxOpenConns(1)
	if err := engine.Sync(new(model.SysUser), new(model.SysUserRole), new(model.SysUserDept), new(model.SysUserPost)); err != nil {
		t.Fatal(err)
	}
	for _, row := range []struct{ name, area, phone string }{
		{"mainland", "+86", "13800138000"},
		{"legacy", "86", "13800138000"},
		{"noarea", "", "13800138000"},
		{"hongkong", "+852", "13800138"},
		{"other", "852", "12345678"},
		{"nophone", "+86", ""},
	} {
		user := model.SysUser{UserName: row.name, UserType: model.UserTypeNormal, PhoneArea: row.area, Phone: row.phone}
		if _, err := engine.InsertOne(&user); err != nil {
			t.Fatal(err)
		}
	}
	service := &SysUserImpl{engine: engine}
	for _, tc := range []struct {
		area, phone string
		want        []string
	}{
		{"", "", []string{"mainland", "legacy", "noarea", "hongkong", "other", "nophone"}},
		{"", "138", []string{"mainland", "legacy", "noarea", "hongkong"}},
		{"+86", "", []string{"mainland", "legacy", "noarea"}},
		{"+852", "138", []string{"hongkong"}},
		{"852", "", []string{"hongkong", "other"}},
		{"+8", "", nil},
	} {
		args := model.SysUserDto{Current: 1, Size: 20}
		args.PhoneArea, args.Phone = tc.area, tc.phone
		total, users, err := service.List(context.Background(), &args)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, user := range users {
			got = append(got, user.UserName)
		}
		if total != int64(len(tc.want)) || !slices.Equal(got, tc.want) {
			t.Errorf("area=%q phone=%q: got %v (total %d), want %v", tc.area, tc.phone, got, total, tc.want)
		}
	}
}
