package hoststream

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	rt "github.com/bluenviron/gortsplib/v4"
	"github.com/bluenviron/gortsplib/v4/pkg/base"
	"github.com/bluenviron/gortsplib/v4/pkg/description"
	"github.com/pion/rtp"
)

func TestTalkbackServerReceivesBackchannelAudio(t *testing.T) {
	var opened, closed atomic.Bool
	gotAudio := make(chan [64]byte, 4)

	srv, err := NewTalkbackServer(TalkbackHooks{
		Open: func(context.Context) error {
			opened.Store(true)
			return nil
		},
		SendAudio: func(_ context.Context, _ uint64, amr [64]byte) error {
			select {
			case gotAudio <- amr:
			default:
			}
			return nil
		},
		CloseAudio: func(context.Context) error {
			closed.Store(true)
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	u, err := base.ParseURL(srv.URL())
	if err != nil {
		t.Fatal(err)
	}
	tr := rt.TransportTCP
	c := &rt.Client{Scheme: u.Scheme, Host: u.Host, Transport: &tr, RequestBackChannels: true}
	if err := c.Start2(); err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	desc, _, err := c.Describe(u)
	if err != nil {
		t.Fatal(err)
	}
	if len(desc.Medias) != 1 || !desc.Medias[0].IsBackChannel {
		t.Fatalf("expected backchannel media, got %+v", desc.Medias)
	}
	medi := desc.Medias[0]
	if _, err := c.Setup(u, medi, 0, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Play(nil); err != nil {
		t.Fatal(err)
	}
	if !opened.Load() {
		t.Fatal("expected Open hook to be called")
	}

	pkt := &rtp.Packet{
		Header: rtp.Header{
			Version:        2,
			PayloadType:    0,
			SequenceNumber: 1,
			Timestamp:      0,
		},
		Payload: make([]byte, 320),
	}
	if err := c.WritePacketRTP(medi, pkt); err != nil {
		t.Fatal(err)
	}

	select {
	case frame := <-gotAudio:
		if frame[0] != 0x3c || frame[32] != 0x3c {
			t.Fatalf("unexpected AMR-NB headers: %x %x", frame[0], frame[32])
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for encoded AMR-NB frame")
	}

	c.Close()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if closed.Load() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("expected CloseAudio hook to be called on disconnect")
}

func TestTalkbackServerAcceptsBackchannelMedia(t *testing.T) {
	srv, err := NewTalkbackServer(TalkbackHooks{
		Open:       func(context.Context) error { return nil },
		SendAudio:  func(context.Context, uint64, [64]byte) error { return nil },
		CloseAudio: func(context.Context) error { return nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	var f *description.Media
	if len(srv.stream.Desc.Medias) != 1 {
		t.Fatal("expected 1 media")
	}
	f = srv.stream.Desc.Medias[0]
	if !f.IsBackChannel || len(f.Formats) < 2 {
		t.Fatalf("unexpected backchannel description: %+v", f)
	}
}
