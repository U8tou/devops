package mygit

import (
	"context"
	"fmt"
	"os"
	"pkg/alog"
	"pkg/shellx"
	"strings"
)

// LocalFun 执行本地 shell 命令。运行时只使用系统 shell 环境，不回退到 cmd。
func LocalFun(arg ...string) (string, error) {
	script := strings.TrimSpace(strings.Join(arg, " "))
	if script == "" {
		return "", fmt.Errorf("empty script")
	}

	rt, err := shellx.Resolve()
	if err != nil {
		msg := shellx.MissingRuntimeMessage()
		fmt.Println(msg)
		alog.Error(msg, err.Error())
		return "", shellx.WrapMissingRuntimeError(err)
	}

	cmd := rt.NewInlineCommand(context.Background(), script)
	cmd.Env = rt.Environ(os.Environ())
	output, err := cmd.CombinedOutput()
	out := string(output)
	if err != nil {
		return out, fmt.Errorf("执行命令失败: %w", err)
	}
	return out, nil
}
