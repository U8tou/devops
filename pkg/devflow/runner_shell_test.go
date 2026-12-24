package devflow

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestRunExecutesScriptFile(t *testing.T) {
	workspace := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	flow := `{"nodes":[{"id":"script","data":{"kind":"execute_script","params":{"cwd":".","script":"printf '%s' \"$SHH_SHELL_TEST\""}}}],"edges":[]}`
	logs, err := Run(ctx, flow, workspace, "shell-test", map[string]string{
		"SHH_SHELL_TEST": "script-file-ok",
	}, nil)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if !strings.Contains(logs, "script-file-ok") {
		t.Fatalf("Run() output does not contain script result, log = %q", logs)
	}
}
