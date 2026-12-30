package link

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/LYJW131/anker-prime-desktop/internal/ff09"
	"github.com/LYJW131/anker-prime-desktop/internal/model"
)

func ackNotifyFrame(c *ff09.Crypto, cmd uint16, result byte) []byte {
	return c.BuildFrame(0x11, cmd|uint16(ff09.FlagAck)<<8, []byte{result, 0xA1, 0x01, 0x31})
}

func TestSendWriteAllowsIntermediateBadBodyWithoutDrainSwallow(t *testing.T) {
	m, _ := model.ByID(model.A2687)
	d := New(Config{Model: m})
	s := &session{
		d:       d,
		crypto:  ff09.NewCrypto(),
		notes:   make(chan []byte, 8),
		writeFn: func(context.Context, []byte) error { return nil },
	}

	// Simulate real A2687 hardware on 0x0206 mode=2: intermediate 0x04 ACK
	// arrives immediately, followed by final 0x00 ACK ~40 ms later (well within
	// PauseSelect = 150 ms). sendWrite must defer draining until after 0x00.
	st := ff09.Step{
		Group:       ff09.GroupTelemetry,
		Command:     ff09.CmdChargerMode,
		Body:        []byte{0xA1, 0x01, 0x21},
		ExpectReply: true,
		Pause:       ff09.PauseSelect,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	s.notes <- ackNotifyFrame(s.crypto, ff09.CmdChargerMode, ff09.ResultBadBody)
	go func() {
		time.Sleep(40 * time.Millisecond)
		s.notes <- ackNotifyFrame(s.crypto, ff09.CmdChargerMode, ff09.ResultOK)
	}()

	if err := s.sendWrite(ctx, st, true); err != nil {
		t.Fatalf("sendWrite with allowIntermediateBadBody=true failed: %v", err)
	}

	// Without allowIntermediateBadBody, a 0x04 ACK must still fail cleanly.
	s.notes <- ackNotifyFrame(s.crypto, ff09.CmdChargerMode, ff09.ResultBadBody)
	err := s.sendWrite(ctx, st, false)
	var rej *CommandRejectedError
	if !errors.As(err, &rej) || rej.Result != ff09.ResultBadBody {
		t.Fatalf("sendWrite with allowIntermediateBadBody=false got %v, want CommandRejectedError(0x04)", err)
	}
}
