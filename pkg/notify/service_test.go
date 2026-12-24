package notify

import (
	"context"
	"errors"
	"pkg/conf"
	"regexp"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type testSender struct {
	code              string
	checkErr, sendErr error
}

func (s *testSender) Check(context.Context) error { return s.checkErr }
func (s *testSender) Send(_ context.Context, _, _, text string) error {
	s.code = regexp.MustCompile("[0-9]{6}").FindString(text)
	return s.sendErr
}

func TestStartup(t *testing.T) {
	for _, mode := range []string{"", "none", "email", "sms", "unknown"} {
		s, err := Open(t.Context(), conf.AuthConf{Notify: mode}, conf.EmailConf{}, conf.SMSConf{}, nil)
		if mode == "" || mode == None {
			if err != nil || s.Mode() != None || s.Send(t.Context(), Challenge{}, "") != ErrDisabled || s.Verify(t.Context(), Challenge{}, "") != ErrDisabled {
				t.Fatal("none should not send or verify")
			}
		} else if err == nil {
			t.Fatalf("%q must not start without a working sender", mode)
		}
	}
	fail := errors.New("sender offline")
	if _, err := New(t.Context(), Email, &testSender{checkErr: fail}, "", nil); !errors.Is(err, fail) {
		t.Fatal(err)
	}
}

func TestCodeLifecycle(t *testing.T) {
	exerciseCodes(t, nil)
}

func exerciseCodes(t *testing.T, store *codeStore) {
	ctx := t.Context()
	sender := &testSender{}
	s, err := New(ctx, Email, sender, "test", nil)
	if err != nil {
		t.Fatal(err)
	}
	if store != nil {
		s.store = store
	}
	issue := func(name string) Challenge {
		ch := Challenge{Register, name + "@example.com", name}
		if err := s.Send(ctx, ch, "ip"); err != nil || len(sender.code) != 6 {
			t.Fatalf("send: %v", err)
		}
		return ch
	}
	ch := issue("first")
	code := sender.code
	if err := s.Send(ctx, ch, "ip2"); err != ErrLimited {
		t.Fatal("no cooldown")
	}
	for _, other := range []Challenge{{Reset, ch.Recipient, ch.Subject}, {Register, "another@example.com", ch.Subject}, {Register, ch.Recipient, "other"}} {
		if s.Verify(ctx, other, code) != ErrInvalid {
			t.Fatal("wrong challenge accepted")
		}
	}
	var success atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Go(func() {
			if s.Verify(ctx, ch, code) == nil {
				success.Add(1)
			}
		})
	}
	wg.Wait()
	if success.Load() != 1 {
		t.Fatalf("expected single consumption, got %d", success.Load())
	}
	ch = issue("attempts")
	wrong := "111111"
	if wrong == sender.code {
		wrong = "222222"
	}
	for i := 0; i < maxAttempts; i++ {
		if s.Verify(ctx, ch, wrong) != ErrInvalid {
			t.Fatal("wrong code accepted")
		}
	}
	if s.Verify(ctx, ch, sender.code) != ErrInvalid {
		t.Fatal("too many attempts")
	}
	ch = issue("expired")
	if s.store.local != nil {
		key := s.store.prefix + "code:" + s.key(ch)
		s.store.local.Set(key, &entry{hash: digest(s.key(ch), sender.code)}, time.Nanosecond)
		time.Sleep(time.Millisecond)
		if s.Verify(ctx, ch, sender.code) != ErrInvalid {
			t.Fatal("expired code accepted")
		}
	}
	ch = Challenge{Register, "failed@example.com", "test"}
	sender.sendErr = errors.New("send failed")
	if s.Send(ctx, ch, "ip") != ErrUnavailable || s.Verify(ctx, ch, sender.code) != ErrInvalid {
		t.Fatal("failed delivery issued a code")
	}
	sender.sendErr = nil
	for i := 4; i < maxPerHour; i++ {
		issue(strconv.Itoa(i))
	}
	if s.Send(ctx, Challenge{Register, "blocked@example.com", "test"}, "ip") != ErrLimited {
		t.Fatal("missing IP limit")
	}
}
