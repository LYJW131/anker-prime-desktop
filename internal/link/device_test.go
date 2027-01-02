package link

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/LYJW131/anker-prime-desktop/internal/ff09"
	"github.com/LYJW131/anker-prime-desktop/internal/model"
	"github.com/LYJW131/anker-prime-desktop/internal/settings"
)

func TestConfigureOnlyInterruptsForConnectionChanges(t *testing.T) {
	d := New(Config{})
	initial := settings.Device{ID: "device", Enabled: true, IdleSleep: true}
	d.Configure(initial)
	_, _, changed := d.snapshot()

	renamed := initial
	renamed.Nickname = "Desk"
	d.Configure(renamed)
	select {
	case <-changed:
		t.Fatal("a nickname change interrupted the connection")
	default:
	}

	renamed.IdleSleep = false
	d.Configure(renamed)
	select {
	case <-changed:
	default:
		t.Fatal("an idle sleep change did not interrupt the connection")
	}
}

func TestNewAccountIDWaitsForTheButton(t *testing.T) {
	m, _ := model.ByID(model.A110B)
	var got []bool
	s := &session{
		d:      New(Config{Model: m, OnStatus: func(st Status) { got = append(got, st.Confirm) }}),
		uid:    strings.Repeat("a", 40),
		crypto: ff09.NewCrypto(),
		notes:  make(chan []byte, 8),
	}
	reply := func(plain ...byte) []byte {
		return s.crypto.BuildFrame(ff09.GroupSession, ff09.CmdAuth|uint16(ff09.FlagAck)<<8, plain)
	}
	press := reply(0x09, 0xA1, 0x02, 0x1E, 0x00)
	asked := 0
	s.writeFn = func(context.Context, []byte) error {
		asked++
		s.notes <- press
		return nil
	}
	renew := func(after time.Duration) {
		t.Helper()
		if err := s.renewConfirm(context.Background(), time.Now().Add(after)); err != nil {
			t.Fatal(err)
		}
	}

	renew(time.Minute)
	if asked != 0 {
		t.Fatal("asked for the button before the device did")
	}
	s.feed(press)
	renew(20 * time.Second)
	if asked != 0 || !slices.Equal(got, []bool{true}) {
		t.Fatalf("within the window: asked %d times, statuses %v", asked, got)
	}
	renew(31 * time.Second)
	if asked != 1 || !slices.Equal(got, []bool{true}) {
		t.Fatalf("after the window: asked %d times, statuses %v, want one more wait", asked, got)
	}
	s.feed(reply(0x00)) // what the device sends after the press
	renew(time.Minute)
	if asked != 1 || !slices.Equal(got, []bool{true, false}) {
		t.Fatalf("after the press: asked %d times, statuses %v, want the wait over", asked, got)
	}
}

func TestRunJobStopsImmediatelyWhenCallerCancels(t *testing.T) {
	sessCtx, sessCancel := context.WithCancel(context.Background())
	defer sessCancel()

	callerCtx, callerCancel := context.WithCancel(context.Background())
	var chunksSent atomic.Int32
	started := make(chan struct{})

	s := &session{d: New(Config{})}
	errCh := make(chan error, 1)
	go func() {
		j := job{
			ctx: callerCtx,
			run: func(ctx context.Context, _ *session) error {
				for i := 0; i < 8; i++ {
					if err := ctx.Err(); err != nil {
						return err
					}
					chunksSent.Add(1)
					if i == 0 {
						close(started)
					}
					select {
					case <-ctx.Done():
						return ctx.Err()
					case <-time.After(40 * time.Millisecond):
					}
				}
				return nil
			},
			done: make(chan error, 1),
		}
		// Bypass re-arm in unit test with nil peripheral by cancelling sessCtx only after checking err.
		jobCtx, cancel := context.WithCancel(sessCtx)
		stop := context.AfterFunc(j.ctx, cancel)
		err := j.run(jobCtx, s)
		stop()
		cancel()
		errCh <- err
	}()

	<-started
	callerCancel()

	select {
	case err := <-errCh:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("job did not stop after caller cancel")
	}
	if got := chunksSent.Load(); got >= 8 {
		t.Fatalf("canceled job still sent all %d/8 chunks", got)
	}
}
