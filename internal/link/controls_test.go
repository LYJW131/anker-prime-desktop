package link

import (
	"context"
	"errors"
	"strings"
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

func coverChunkAckFrame(c *ff09.Crypto, result byte, nextIdx uint16) []byte {
	plain := []byte{
		result,
		0xA1, 0x01, 0x31,
		0xA2, 0x03, 0x02, byte(nextIdx), byte(nextIdx >> 8),
	}
	return c.BuildFrame(0x11, ff09.CmdTransferData|uint16(ff09.FlagAck)<<8, plain)
}

func TestSelectCoverDetectsChunkIndexMismatch(t *testing.T) {
	m, _ := model.ByID(model.A2687)
	d := New(Config{Model: m})
	s := &session{
		d:       d,
		uid:     strings.Repeat("a", 40),
		crypto:  ff09.NewCrypto(),
		notes:   make(chan []byte, 32),
		coverID: -1,
	}

	var sentChunks int
	s.writeFn = func(_ context.Context, wire []byte) error {
		var asm ff09.Assembler
		for _, raw := range asm.Feed(wire) {
			f, ok := ff09.ParseFrame(raw)
			if !ok {
				continue
			}
			switch f.Command {
			case ff09.CmdSelectCover:
				s.notes <- ackNotifyFrame(s.crypto, ff09.CmdSelectCover, ff09.ResultNotOnDevice)
			case ff09.CmdTransferStart:
				s.notes <- ackNotifyFrame(s.crypto, ff09.CmdTransferStart, ff09.ResultOK)
			case ff09.CmdTransferData:
				sentChunks++
				if sentChunks == ff09.AckEvery {
					// Simulate 2 lost unacked BLE packets: charger only received 8 chunks.
					s.notes <- coverChunkAckFrame(s.crypto, ff09.ResultOK, 8)
				}
			}
		}
		return nil
	}

	jpeg := make([]byte, 12*ff09.ChunkSize)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := s.selectCover(ctx, 1005, ff09.JPEGHash(jpeg), jpeg, nil)
	if !errors.Is(err, ErrCoverChunkLost) {
		t.Fatalf("selectCover got %v, want ErrCoverChunkLost", err)
	}
	var mm *CoverChunkMismatchError
	if !errors.As(err, &mm) || mm.Got != 8 || mm.Want != 10 {
		t.Fatalf("mismatch detail = %+v, want Got=8 Want=10", mm)
	}
}

func TestSelectCoverSucceedsWhenChunkIndicesMatch(t *testing.T) {
	m, _ := model.ByID(model.A2687)
	d := New(Config{Model: m})
	s := &session{
		d:       d,
		uid:     strings.Repeat("a", 40),
		crypto:  ff09.NewCrypto(),
		notes:   make(chan []byte, 32),
		coverID: -1,
	}

	const coverID = 1006
	const totalChunks = 12
	var sentChunks int
	var lastProgress [2]int
	s.writeFn = func(_ context.Context, wire []byte) error {
		var asm ff09.Assembler
		for _, raw := range asm.Feed(wire) {
			f, ok := ff09.ParseFrame(raw)
			if !ok {
				continue
			}
			switch f.Command {
			case ff09.CmdSelectCover:
				s.notes <- ackNotifyFrame(s.crypto, ff09.CmdSelectCover, ff09.ResultNotOnDevice)
			case ff09.CmdTransferStart:
				s.notes <- ackNotifyFrame(s.crypto, ff09.CmdTransferStart, ff09.ResultOK)
			case ff09.CmdTransferData:
				sentChunks++
				if sentChunks == ff09.AckEvery {
					s.notes <- coverChunkAckFrame(s.crypto, ff09.ResultOK, uint16(sentChunks))
				} else if sentChunks == totalChunks {
					s.notes <- coverChunkAckFrame(s.crypto, ff09.ResultTransferComplete, uint16(sentChunks))
					s.coverID = coverID
				}
			}
		}
		return nil
	}

	jpeg := make([]byte, totalChunks*ff09.ChunkSize)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := s.selectCover(ctx, coverID, ff09.JPEGHash(jpeg), jpeg, func(done, total int) {
		lastProgress = [2]int{done, total}
	})
	if err != nil {
		t.Fatalf("selectCover failed: %v", err)
	}
	if lastProgress != [2]int{totalChunks, totalChunks} {
		t.Fatalf("progress = %v, want [%d %d]", lastProgress, totalChunks, totalChunks)
	}
}
