package shellx

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestGitBashCandidatesFromGitPath(t *testing.T) {
	root := t.TempDir()
	cases := []struct {
		name    string
		path    string
		isFile  bool
		wantAny []string
	}{
		{
			name:   "git cmd path",
			path:   filepath.Join(root, "cmd", "git.exe"),
			isFile: true,
			wantAny: []string{
				filepath.Join(root, "bin", "bash.exe"),
				filepath.Join(root, "usr", "bin", "bash.exe"),
			},
		},
		{
			name:   "git mingw64 bin path",
			path:   filepath.Join(root, "mingw64", "bin", "git.exe"),
			isFile: true,
			wantAny: []string{
				filepath.Join(root, "bin", "bash.exe"),
				filepath.Join(root, "usr", "bin", "bash.exe"),
			},
		},
		{
			name:   "git exec path",
			path:   filepath.Join(root, "mingw64", "libexec", "git-core"),
			isFile: false,
			wantAny: []string{
				filepath.Join(root, "bin", "bash.exe"),
				filepath.Join(root, "usr", "bin", "bash.exe"),
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.isFile {
				touchFile(t, tc.path)
			} else {
				touchDir(t, tc.path)
			}

			got := gitBashCandidatesFromGitPath(tc.path)
			for _, want := range tc.wantAny {
				if !slices.Contains(got, want) {
					t.Fatalf("candidate %q not found in %v", want, got)
				}
			}
		})
	}
}

func touchFile(t *testing.T, path string) {
	t.Helper()
	touchDir(t, filepath.Dir(path))
	if err := os.WriteFile(path, []byte{}, 0o600); err != nil {
		t.Fatalf("create file %s: %v", path, err)
	}
}

func touchDir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatalf("create dir %s: %v", path, err)
	}
}
