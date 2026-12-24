package email

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"pkg/conf"
	"strings"
	"testing"
	"time"
)

// 使用测试证书在本机模拟 SMTP，不使用配置文件中的真实凭据或收件人。
func TestSMTP(t *testing.T) {
	fixture := httptest.NewTLSServer(nil)
	defer fixture.Close()
	roots := x509.NewCertPool()
	roots.AddCert(fixture.Certificate())
	for _, tc := range []struct {
		name                        string
		startTLS, send, deny, proxy bool
	}{
		{"implicit TLS probe", false, false, false, false},
		{"implicit TLS through HTTP proxy", false, false, false, true},
		{"STARTTLS send", true, true, false, false},
		{"rejected auth", false, false, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer l.Close()
			proxyURL := ""
			var proxyListener net.Listener
			var proxyDone chan error
			if tc.proxy {
				proxyListener, err = net.Listen("tcp", "127.0.0.1:0")
				if err != nil {
					t.Fatal(err)
				}
				defer proxyListener.Close()
				proxyURL = "http://" + proxyListener.Addr().String()
				proxyDone = make(chan error, 1)
				go func() {
					conn, err := proxyListener.Accept()
					if err != nil {
						proxyDone <- err
						return
					}
					defer conn.Close()
					request, err := http.ReadRequest(bufio.NewReader(conn))
					if err != nil {
						proxyDone <- err
						return
					}
					if request.Method != http.MethodConnect || request.Host != l.Addr().String() {
						proxyDone <- fmt.Errorf("unexpected CONNECT request %q %q", request.Method, request.Host)
						return
					}
					upstream, err := net.Dial("tcp", request.Host)
					if err != nil {
						proxyDone <- err
						return
					}
					defer upstream.Close()
					if _, err := fmt.Fprint(conn, "HTTP/1.1 200 Connection Established\r\n\r\n"); err != nil {
						proxyDone <- err
						return
					}
					go func() {
						_, _ = io.Copy(upstream, conn)
						_ = upstream.Close()
					}()
					_, err = io.Copy(conn, upstream)
					proxyDone <- err
				}()
			}
			sender, err := New(conf.SMTPConf{Host: "127.0.0.1", Port: l.Addr().(*net.TCPAddr).Port, Username: "sender@example.com", Password: "test", Proxy: proxyURL, UseTLS: !tc.startTLS, UseSTARTTLS: tc.startTLS})
			if err != nil {
				t.Fatal(err)
			}
			sender.tlsConfig.RootCAs = roots
			done := make(chan error, 1)
			go func() {
				conn, err := l.Accept()
				if err != nil {
					done <- err
					return
				}
				defer conn.Close()
				_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
				config := &tls.Config{Certificates: fixture.TLS.Certificates, MinVersion: tls.VersionTLS12}
				if !tc.startTLS {
					conn = tls.Server(conn, config)
				}
				reader := bufio.NewReader(conn)
				fmt.Fprint(conn, "220 test SMTP\r\n")
				step := func(prefix, response string) bool {
					line, err := reader.ReadString('\n')
					if err != nil || !strings.HasPrefix(line, prefix) {
						done <- fmt.Errorf("expected %s, error %v", prefix, err)
						return false
					}
					fmt.Fprint(conn, response+"\r\n")
					return true
				}
				if tc.startTLS {
					if !step("EHLO ", "250-test\r\n250 STARTTLS") || !step("STARTTLS", "220 ready") {
						return
					}
					conn = tls.Server(conn, config)
					reader = bufio.NewReader(conn)
				}
				if !step("EHLO ", "250-test\r\n250 AUTH PLAIN") {
					return
				}
				if tc.deny {
					if !step("AUTH PLAIN ", "535 failed") {
						return
					}
					if !step("*", "501 canceled") || !step("QUIT", "221 bye") {
						return
					}
					done <- nil
					return
				}
				if !step("AUTH PLAIN ", "235 ok") || !step("MAIL FROM:<sender@example.com>", "250 ok") {
					return
				}
				if tc.send {
					if !step("RCPT TO:<client@example.com>", "250 ok") || !step("DATA", "354 continue") {
						return
					}
					var content strings.Builder
					for {
						line, err := reader.ReadString('\n')
						if err != nil {
							done <- err
							return
						}
						if line == ".\r\n" {
							break
						}
						content.WriteString(line)
					}
					if !strings.Contains(content.String(), "654321") {
						done <- fmt.Errorf("missing message")
						return
					}
					fmt.Fprint(conn, "250 queued\r\n")
				} else if !step("RSET", "250 reset") {
					return
				}
				if !step("QUIT", "221 bye") {
					return
				}
				done <- nil
			}()
			if tc.send {
				err = sender.Send(t.Context(), "client@example.com", "验证码", "654321")
			} else {
				err = sender.Check(t.Context())
			}
			if (err != nil) != tc.deny {
				t.Fatalf("unexpected SMTP result: %v", err)
			}
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			if tc.proxy {
				if err := <-proxyDone; err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
