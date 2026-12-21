package hoststream

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"time"

	"github.com/Chrisalvir1/Wyze-OG/internal/talkback"
)

// PlayPCM streams signed 16-bit little-endian mono PCM at 16 kHz to the
// speaker. Cancelling ctx stops playback. The reader must unblock on cancel.
func (t *TalkbackServer) PlayPCM(ctx context.Context, pcm io.Reader) (err error) {
	t.mu.Lock()
	if t.active != nil || t.playing {
		t.mu.Unlock()
		return errors.New("camera speaker is busy")
	}
	t.playing = true
	t.mu.Unlock()
	defer func() {
		t.mu.Lock()
		t.playing = false
		t.mu.Unlock()
	}()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(t.ctx, cancel)
	defer stop()
	encoder, err := talkback.NewEncoder()
	if err != nil {
		return err
	}
	openCtx, cancelOpen := context.WithTimeout(ctx, 5*time.Second)
	err = t.hooks.Open(openCtx)
	cancelOpen()
	if err != nil {
		return err
	}
	defer func() {
		closeCtx, cancelClose := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancelClose()
		if closeErr := t.hooks.CloseAudio(closeCtx); closeErr != nil && t.hooks.Report != nil {
			t.hooks.Report("OG speaker close failed: " + closeErr.Error())
		}
	}()
	timestamp := uint64(time.Since(talkbackClockOrigin).Milliseconds())
	var raw [640]byte
	var samples [320]int16
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()
	for {
		n, readErr := io.ReadFull(pcm, raw[:])
		if readErr != nil && readErr != io.EOF && readErr != io.ErrUnexpectedEOF {
			return readErr
		}
		if n == 0 {
			return ctx.Err()
		}
		if n%2 != 0 {
			return errors.New("incomplete PCM sample")
		}
		clear(raw[n:])
		for i := range samples {
			samples[i] = int16(binary.LittleEndian.Uint16(raw[i*2:]))
		}
		encoded, err := encoder.Encode(samples[:])
		if err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
		sendCtx, cancelSend := context.WithTimeout(ctx, 500*time.Millisecond)
		err = t.hooks.SendAudio(sendCtx, timestamp, encoded)
		cancelSend()
		if err != nil {
			return err
		}
		timestamp += 20
		if readErr == io.ErrUnexpectedEOF {
			return nil
		}
	}
}
