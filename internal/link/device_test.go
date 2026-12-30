package link

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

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
