package mygit

import (
	"strings"
	"testing"
)

func TestLocalFunRunsCommandWithShell(t *testing.T) {
	output, err := LocalFun("printf", "'local-fun-ok'")
	if err != nil {
		t.Fatalf("LocalFun() error = %v", err)
	}
	if !strings.Contains(output, "local-fun-ok") {
		t.Fatalf("LocalFun() output = %q, want local-fun-ok", output)
	}
}
