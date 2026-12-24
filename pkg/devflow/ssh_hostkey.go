package devflow

import (
	"fmt"
	"os"
	"path/filepath"
	"pkg/conf"
	"strings"

	gitssh "github.com/go-git/go-git/v6/plumbing/transport/ssh"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

func sshHostKeyCallback() (ssh.HostKeyCallback, error) {
	if conf.Devops.InsecureSkipSSHHostKey {
		return ssh.InsecureIgnoreHostKey(), nil
	}
	files := knownHostsFiles(conf.Devops.SSHKnownHostsFile)
	if len(files) == 0 {
		return nil, fmt.Errorf("ssh known_hosts file not found; set devops.sshKnownHostsFile or SHH_DEVOPS_INSECURE_SKIP_SSH_HOST_KEY=true for trusted dev-only use")
	}
	return knownhosts.New(files...)
}

func gitHostKeyCallback() (ssh.HostKeyCallback, error) {
	if conf.Devops.InsecureSkipSSHHostKey {
		return ssh.InsecureIgnoreHostKey(), nil
	}
	files := knownHostsFiles(conf.Devops.SSHKnownHostsFile)
	if len(files) == 0 {
		return nil, fmt.Errorf("git ssh known_hosts file not found; set devops.sshKnownHostsFile or SHH_DEVOPS_INSECURE_SKIP_SSH_HOST_KEY=true for trusted dev-only use")
	}
	return gitssh.NewKnownHostsCallback(files...)
}

func knownHostsFiles(configured string) []string {
	candidates := splitKnownHostsFiles(configured)
	if len(candidates) == 0 {
		candidates = defaultKnownHostsCandidates()
	}
	out := make([]string, 0, len(candidates))
	for _, p := range candidates {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			out = append(out, p)
		}
	}
	return out
}

func splitKnownHostsFiles(raw string) []string {
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ';' || r == '\n' || r == '\r'
	})
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func defaultKnownHostsCandidates() []string {
	var out []string
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		out = append(out, filepath.Join(home, ".ssh", "known_hosts"))
	}
	out = append(out, "/etc/ssh/ssh_known_hosts")
	return out
}
