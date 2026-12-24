package shellx

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"
)

const (
	windowsMissingRuntimeMessage = "当前系统环境git bash 不存在，请安装"
	bashMissingRuntimeMessage    = "当前系统环境bash 不存在，请安装"
)

var ErrRuntimeMissing = errors.New("shell runtime missing")

type MissingRuntimeError struct {
	Reason string
	Cause  error
}

func (e *MissingRuntimeError) Error() string {
	if e.Cause == nil {
		return fmt.Sprintf("%v: %s", ErrRuntimeMissing, e.Reason)
	}
	return fmt.Sprintf("%v: %s: %v", ErrRuntimeMissing, e.Reason, e.Cause)
}

func (e *MissingRuntimeError) Unwrap() error {
	return e.Cause
}

func IsRuntimeMissing(err error) bool {
	var missing *MissingRuntimeError
	return errors.Is(err, ErrRuntimeMissing) || errors.As(err, &missing)
}

func MissingRuntimeMessage() string {
	if goruntime.GOOS == "windows" {
		return windowsMissingRuntimeMessage
	}
	return bashMissingRuntimeMessage
}

func WrapMissingRuntimeError(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", MissingRuntimeMessage(), err)
}

type Runtime struct {
	ShellPath string
	GitPath   string
}

func Resolve() (*Runtime, error) {
	if goruntime.GOOS == "windows" {
		return resolveWindowsGitBash()
	}
	return resolveBash()
}

func (r *Runtime) NewScriptFileCommand(ctx context.Context, scriptPath string) *exec.Cmd {
	return exec.CommandContext(ctx, r.ShellPath, "--noprofile", "--norc", scriptPath)
}

func (r *Runtime) NewInlineCommand(ctx context.Context, script string) *exec.Cmd {
	return exec.CommandContext(ctx, r.ShellPath, "--noprofile", "--norc", "-c", script)
}

func (r *Runtime) Environ(base []string) []string {
	return append([]string{}, base...)
}

func (r *Runtime) GitVersion(ctx context.Context) (string, error) {
	cmd := r.NewInlineCommand(ctx, "git --version")
	cmd.Env = r.Environ(os.Environ())
	out, err := cmd.CombinedOutput()
	if err != nil {
		return strings.TrimSpace(string(out)), err
	}
	return strings.TrimSpace(string(out)), nil
}

func (r *Runtime) ShellVersion(ctx context.Context) (string, error) {
	cmd := r.NewInlineCommand(ctx, `printf '%s' "${BASH_VERSION:-$0}"`)
	cmd.Env = r.Environ(os.Environ())
	out, err := cmd.CombinedOutput()
	if err != nil {
		return strings.TrimSpace(string(out)), err
	}
	return strings.TrimSpace(string(out)), nil
}

func resolveWindowsGitBash() (*Runtime, error) {
	bashPath, err := findWindowsGitBash()
	if err != nil {
		return nil, err
	}

	rt := &Runtime{ShellPath: bashPath}
	if gitPath, err := findGitExecutable(); err == nil {
		rt.GitPath = gitPath
	}
	if _, err := rt.GitVersion(context.Background()); err != nil {
		return nil, &MissingRuntimeError{Reason: "git is not executable through Git Bash", Cause: err}
	}
	return rt, nil
}

func findWindowsGitBash() (string, error) {
	var causes []error

	var candidates []string
	if gitPath, err := findGitExecutable(); err == nil {
		candidates = append(candidates, gitBashCandidatesFromGitPath(gitPath)...)
		if execPath, err := gitExecPath(gitPath); err == nil {
			candidates = append(candidates, gitBashCandidatesFromGitPath(execPath)...)
		} else {
			causes = append(causes, err)
		}
	} else {
		causes = append(causes, err)
	}
	candidates = append(candidates, bashCandidatesFromPath(&causes)...)
	candidates = append(candidates, windowsCommonGitBashCandidates()...)

	for _, candidate := range uniqueCleanPaths(candidates) {
		if stat, err := os.Stat(candidate); err != nil || stat.IsDir() {
			if err != nil {
				causes = append(causes, err)
			}
			continue
		}
		if err := validateGitBash(candidate); err == nil {
			return candidate, nil
		} else {
			causes = append(causes, err)
		}
	}

	return "", &MissingRuntimeError{Reason: "Git Bash bash.exe is not in PATH or Git installation directory", Cause: errors.Join(causes...)}
}

func findGitExecutable() (string, error) {
	var causes []error
	for _, name := range []string{"git.exe", "git"} {
		path, err := exec.LookPath(name)
		if err == nil && path != "" {
			return path, nil
		}
		causes = append(causes, err)
	}
	return "", errors.Join(causes...)
}

func gitExecPath(gitPath string) (string, error) {
	cmd := exec.Command(gitPath, "--exec-path")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	execPath := strings.TrimSpace(string(out))
	if execPath == "" {
		return "", fmt.Errorf("git --exec-path returned empty path")
	}
	return filepath.FromSlash(execPath), nil
}

func bashCandidatesFromPath(causes *[]error) []string {
	var candidates []string
	for _, name := range []string{"bash.exe", "bash"} {
		path, err := exec.LookPath(name)
		if err == nil && path != "" {
			candidates = append(candidates, path)
			continue
		}
		if causes != nil {
			*causes = append(*causes, err)
		}
	}
	return candidates
}

func gitBashCandidatesFromGitPath(gitPath string) []string {
	gitPath = filepath.Clean(filepath.FromSlash(gitPath))
	if st, err := os.Stat(gitPath); err == nil && !st.IsDir() {
		gitPath = filepath.Dir(gitPath)
	}

	var candidates []string
	for _, root := range pathAndParents(gitPath, 6) {
		candidates = append(candidates,
			filepath.Join(root, "bin", "bash.exe"),
			filepath.Join(root, "usr", "bin", "bash.exe"),
			filepath.Join(root, "mingw64", "bin", "bash.exe"),
			filepath.Join(root, "mingw64", "usr", "bin", "bash.exe"),
		)
	}
	return candidates
}

func pathAndParents(path string, limit int) []string {
	var out []string
	path = filepath.Clean(path)
	for i := 0; path != "." && path != string(filepath.Separator) && i < limit; i++ {
		out = append(out, path)
		parent := filepath.Dir(path)
		if parent == path {
			break
		}
		path = parent
	}
	return out
}

func uniqueCleanPaths(paths []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(paths))
	for _, path := range paths {
		path = filepath.Clean(filepath.FromSlash(strings.TrimSpace(path)))
		if path == "" || path == "." {
			continue
		}
		key := strings.ToLower(path)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, path)
	}
	return out
}

func windowsCommonGitBashCandidates() []string {
	var candidates []string
	for _, root := range []string{
		os.Getenv("ProgramFiles"),
		os.Getenv("ProgramFiles(x86)"),
		filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs"),
	} {
		if root == "" {
			continue
		}
		gitRoot := filepath.Join(root, "Git")
		candidates = append(candidates,
			filepath.Join(gitRoot, "bin", "bash.exe"),
			filepath.Join(gitRoot, "usr", "bin", "bash.exe"),
		)
	}
	return candidates
}

func validateGitBash(bashPath string) error {
	cmd := exec.Command(bashPath, "--noprofile", "--norc", "-c", "uname -s")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return &MissingRuntimeError{Reason: fmt.Sprintf("%s is not executable", bashPath), Cause: err}
	}
	uname := strings.TrimSpace(string(out))
	if !isGitBashUname(uname) {
		return &MissingRuntimeError{Reason: fmt.Sprintf("%s is not Git Bash, uname=%q", bashPath, uname)}
	}
	return nil
}

func resolveBash() (*Runtime, error) {
	bashPath, err := exec.LookPath("bash")
	if err != nil {
		return nil, &MissingRuntimeError{Reason: "bash is not in PATH", Cause: err}
	}
	return &Runtime{ShellPath: bashPath}, nil
}

func isGitBashUname(uname string) bool {
	uname = strings.ToUpper(uname)
	return strings.Contains(uname, "MINGW") || strings.Contains(uname, "MSYS")
}
