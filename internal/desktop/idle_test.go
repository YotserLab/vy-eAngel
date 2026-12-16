package desktop

import (
	"errors"
	"testing"
	"time"
)

type scriptedIdleSource struct {
	value uint64
	err   error
	calls int
}

func (s *scriptedIdleSource) IdleMilliseconds() (uint64, error) {
	s.calls++
	return s.value, s.err
}

func Test_DSK_R02_DSK_R02aIdlePollerPollsAtMostOncePerSecond(t *testing.T) {
	source := &scriptedIdleSource{value: 1234}
	now := time.Unix(1000, 0)
	poller := NewIdlePoller(source, func() time.Time { return now })

	if status := poller.Status(); !status.Available || status.IdleMilliseconds != 1234 {
		t.Fatalf("first status = %#v, want available 1234ms", status)
	}
	if source.calls != 1 {
		t.Fatalf("calls after first poll = %d, want 1", source.calls)
	}

	now = now.Add(999 * time.Millisecond)
	if status := poller.Status(); !status.Available || status.IdleMilliseconds != 1234 {
		t.Fatalf("cached status = %#v, want available 1234ms", status)
	}
	if source.calls != 1 {
		t.Fatalf("calls within one second = %d, want 1", source.calls)
	}

	now = now.Add(time.Millisecond)
	poller.Status()
	if source.calls != 2 {
		t.Fatalf("calls after one second = %d, want 2", source.calls)
	}
}

func Test_DSK_R02_DSK_R02bProviderErrorReturnsUnavailableWithoutStoppingPet(t *testing.T) {
	source := &scriptedIdleSource{err: errors.New("dbus unavailable")}
	poller := NewIdlePoller(source, time.Now)

	status := poller.Status()

	if status.Available {
		t.Fatal("provider error should make idle status unavailable")
	}
	if source.calls != 1 {
		t.Fatalf("calls = %d, want 1", source.calls)
	}
}

type recordingMutterCaller struct {
	method string
	value  uint64
	err    error
}

func (c *recordingMutterCaller) Call(method string) (uint64, error) {
	c.method = method
	return c.value, c.err
}

func Test_DSK_R01MutterSourceReadsExactIdleMonitorMethod(t *testing.T) {
	caller := &recordingMutterCaller{value: 4567}
	source := NewMutterIdleSourceWithCaller(caller)

	got, err := source.IdleMilliseconds()

	if err != nil {
		t.Fatalf("IdleMilliseconds error = %v", err)
	}
	if got != 4567 {
		t.Fatalf("idle milliseconds = %d, want 4567", got)
	}
	want := "org.gnome.Mutter.IdleMonitor.GetIdletime"
	if caller.method != want {
		t.Fatalf("D-Bus method = %q, want %q", caller.method, want)
	}
}

type scriptedIdle struct {
	value uint64
	err   error
}

func (s scriptedIdle) IdleMilliseconds() (uint64, error) { return s.value, s.err }
func Test_INT_R06FallbackIdleProviderUsedWhenPrimaryFails(t *testing.T) {
	src := FallbackIdleSource{primary: scriptedIdle{err: errors.New("down")}, secondary: scriptedIdle{value: 42}}
	v, err := src.IdleMilliseconds()
	if err != nil || v != 42 {
		t.Fatalf("v=%d err=%v", v, err)
	}
}
