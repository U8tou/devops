package devflow

import (
	"context"
	"os/exec"
	"runtime"
	"strconv"
)

// runCmdWithContext 运行子进程并在 ctx 取消时强制终止（Windows 下含子进程树）。
func runCmdWithContext(ctx context.Context, cmd *exec.Cmd) error {
	if ctx == nil {
		return cmd.Run()
	}
	errCh := make(chan error, 1)
	go func() {
		errCh <- cmd.Run()
	}()
	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		killCmdProcess(cmd)
		<-errCh
		return ctx.Err()
	}
}

func killCmdProcess(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	pid := cmd.Process.Pid
	_ = cmd.Process.Kill()
	if runtime.GOOS == "windows" && pid > 0 {
		_ = exec.Command("taskkill", "/F", "/T", "/PID", strconv.Itoa(pid)).Run()
	}
}
