package sysconf

import (
	"context"
	"encoding/json"
	"pkg/db"
	"pkg/errs"
	"system/model"
)

// 每次读取当前配置，避免多实例或其他已打开的注册页继续使用旧开关。
func read(ctx context.Context) (map[string]json.RawMessage, error) {
	var row model.SysConf
	found, err := db.GetDb().Context(ctx).ID(model.SystemConfID).Get(&row)
	if err != nil {
		return nil, errs.Sys(err)
	}
	if !found {
		return nil, errs.ERR_DB_NO_EXIST
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(row.Conf), &fields); err != nil || fields == nil {
		return nil, errs.New("系统动态配置格式错误")
	}
	return fields, nil
}

func AllowRegister(ctx context.Context) (bool, error) {
	fields, err := read(ctx)
	if err != nil {
		return false, err
	}
	raw, exists := fields["allowRegister"]
	if !exists {
		return true, nil
	}
	var enabled *bool
	if err := json.Unmarshal(raw, &enabled); err != nil || enabled == nil {
		return false, errs.New("注册开关配置格式错误")
	}
	return *enabled, nil
}

func RequireRegistration(ctx context.Context) error {
	enabled, err := AllowRegister(ctx)
	if err != nil {
		return err
	}
	if !enabled {
		return errs.New("当前未开放用户注册，请联系管理员")
	}
	return nil
}

func SetAllowRegister(ctx context.Context, enabled bool, userID int64) error {
	fields, err := read(ctx)
	if err != nil {
		return err
	}
	fields["allowRegister"], _ = json.Marshal(enabled)
	data, err := json.Marshal(fields)
	if err != nil {
		return errs.Sys(err)
	}
	_, err = db.GetDb().Context(ctx).ID(model.SystemConfID).Cols("conf", "update_by").
		Update(&model.SysConf{Conf: string(data), UpdateBy: userID})
	return errs.Sys(err)
}
