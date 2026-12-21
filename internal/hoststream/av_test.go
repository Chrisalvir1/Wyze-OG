package hoststream

import (
	"bytes"
	"context"
	"encoding/binary"
	rt "github.com/bluenviron/gortsplib/v4"
	"github.com/bluenviron/gortsplib/v4/pkg/base"
	"github.com/bluenviron/gortsplib/v4/pkg/description"
	"github.com/bluenviron/gortsplib/v4/pkg/format"
	"github.com/pion/rtp"
	"io"
	"os"
	"testing"
	"time"
)

var avGOP = []byte{0, 0, 0, 1, 103, 66, 192, 31, 218, 1, 64, 22, 236, 4, 64, 0, 0, 0, 1, 104, 206, 60, 128, 0, 0, 0, 1, 101, 51}

func record(us uint64) []byte {
	b := make([]byte, 350)
	copy(b, []byte{255, 255, 255, 136, 0, 0, 1})
	binary.LittleEndian.PutUint32(b[8:], uint32(len(avGOP)))
	binary.LittleEndian.PutUint64(b[12:], us)
	binary.LittleEndian.PutUint64(b[20:], us)
	binary.LittleEndian.PutUint16(b[28:], 320)
	copy(b[30:], b[:28])
	return append(b, avGOP...)
}
func TestAVSplit(t *testing.T) {
	b := record(20000)
	for i := 0; i < len(b); i++ {
		calls := 0
		w := avReader{emit: func(m bool, u uint64, p []byte) error {
			want := avGOP
			if m {
				want = b[30:350]
			}
			if m != (calls%2 == 0) || u != 20000 || !bytes.Equal(p, want) {
				t.Fatal(i)
			}
			calls++
			return nil
		}}
		w.Write(b[:i])
		if calls != 0 {
			t.Fatal("partial")
		}
		w.Write(append(bytes.Clone(b[i:]), b...))
		if calls != 4 {
			t.Fatal(calls)
		}
	}
	b[29] = 2
	w := avReader{emit: func(bool, uint64, []byte) error { t.Fatal("bad size"); return nil }}
	w.Write(b)
	if w.invalid != 1 {
		t.Fatal(w.invalid)
	}
}
func TestAVRTSP(t *testing.T) {
	s, e := NewAV(func(ctx context.Context, w io.Writer) error {
		for i := 1; ; i++ {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(20 * time.Millisecond):
			}
			if _, err := w.Write(record(uint64(i) * 20000)); err != nil {
				return err
			}
		}
	}, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	u, _ := base.ParseURL(s.URL())
	tr := rt.TransportTCP
	c := rt.Client{Scheme: u.Scheme, Host: u.Host, Transport: &tr}
	if e = c.Start2(); e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	d, _, e := c.Describe(u)
	if e != nil {
		t.Fatal(e)
	}
	if e = c.SetupAll(d.BaseURL, d.Medias); e != nil {
		t.Fatal(e)
	}
	received := make(chan description.MediaType, 16)
	c.OnPacketRTPAny(func(m *description.Media, f format.Format, p *rtp.Packet) {
		if m.Type == description.MediaTypeAudio && (f.ClockRate() != 16000 || len(p.Payload) != 320) {
			t.Error("unexpected audio")
		}
		select {
		case received <- m.Type:
		default:
		}
	})
	if _, e = c.Play(nil); e != nil {
		t.Fatal(e)
	}
	seen := map[description.MediaType]bool{}
	timer := time.After(time.Second)
	for len(seen) < 2 {
		select {
		case m := <-received:
			seen[m] = true
		case <-timer:
			t.Fatal(seen)
		}
	}
}

// Optional offline check for an existing private legacy capture. Only some
// headers survive the old extractor. Never use this scan in the live path.
func TestLegacyRecords(t *testing.T) {
	path := os.Getenv("OG_LEGACY_SAMPLE")
	if path == "" {
		t.Skip()
	}
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	mic, video := 0, 0
	w := avReader{emit: func(m bool, us uint64, p []byte) error {
		if m {
			mic++
		} else if bytes.HasPrefix(p, []byte{0, 0, 0, 1}) {
			video++
		}
		return nil
	}}
	for len(b) >= 28 {
		i := bytes.Index(b, []byte{255, 255, 255, 136})
		if i < 0 || len(b)-i < 28 {
			break
		}
		b = b[i:]
		n := 28 + 322*int(binary.LittleEndian.Uint16(b[6:])) + int(binary.LittleEndian.Uint32(b[8:]))
		if n > len(b) {
			break
		}
		if _, err := w.Write(b[:n]); err != nil {
			t.Fatal(err)
		}
		b = b[n:]
	}
	t.Logf("audio blocks=%d video=%d invalid=%d", mic, video, w.invalid)
	if mic == 0 || video == 0 || w.invalid != 0 {
		t.Fail()
	}
}

func TestAudioOnlyBatch(t *testing.T) {
	b := record(90000)[:350]
	b = append(b, b[28:]...)
	b[6] = 2
	binary.LittleEndian.PutUint32(b[8:], 0)
	// Even a complete first block cannot be emitted until both validate.
	calls := 0
	w := avReader{emit: func(mic bool, us uint64, p []byte) error {
		if !mic || len(p) != 320 || us != 90000+uint64(calls)*20000 {
			t.Fatal(mic, us, len(p))
		}
		calls++
		return nil
	}}
	w.Write(b[:350])
	if calls != 0 {
		t.Fatal("early mic")
	}
	w.Write(b[350:])
	if calls != 2 {
		t.Fatal(calls)
	}
	b[350] = 0
	w.Write(b)
	if calls != 2 || w.invalid != 1 {
		t.Fatal("partial invalid batch")
	}
}

func TestAVNoMicrophone(t *testing.T) {
	b := record(90000)
	b[6] = 0
	b = append(b[:28], b[350:]...)
	done := make(chan struct{})
	s, err := NewAV(func(ctx context.Context, w io.Writer) error {
		defer close(done)
		for i := 1; i <= 4; i++ {
			binary.LittleEndian.PutUint64(b[12:], uint64(i)*50000)
			if _, err := w.Write(b); err != nil {
				t.Error(err)
				return err
			}
		}
		<-ctx.Done()
		return ctx.Err()
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.start()
	select {
	case <-s.ready:
		t.Fatal("advertised absent microphone")
	case <-time.After(150 * time.Millisecond):
	}
	s.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("upstream leaked")
	}
}
