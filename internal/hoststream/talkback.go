package hoststream

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/Chrisalvir1/Wyze-OG/internal/talkback"
	rt "github.com/bluenviron/gortsplib/v4"
	"github.com/bluenviron/gortsplib/v4/pkg/base"
	"github.com/bluenviron/gortsplib/v4/pkg/description"
	"github.com/bluenviron/gortsplib/v4/pkg/format"
	"github.com/pion/rtp"
)

var talkbackClockOrigin = time.Now()

// TalkbackHooks connects an RTSP backchannel client to an active camera speaker session.
type TalkbackHooks struct {
	Open       func(context.Context) error
	SendAudio  func(context.Context, uint64, [64]byte) error
	CloseAudio func(context.Context) error
	Report     func(string)
}

// TalkbackServer accepts RTSP backchannel audio (DESCRIBE/PLAY sendonly or ANNOUNCE/RECORD)
// on a private loopback URL and forwards 20 ms AMR-NB blocks to the camera transport.
type TalkbackServer struct {
	srv    *rt.Server
	stream *rt.ServerStream
	path   string
	url    string
	hooks  TalkbackHooks

	ctx    context.Context
	cancel context.CancelFunc
	once   sync.Once

	mu        sync.Mutex
	active    *rt.ServerSession
	playing   bool
	lastStats string
}

func backchannelMedia() *description.Media {
	return &description.Media{
		Type:          description.MediaTypeAudio,
		IsBackChannel: true,
		Formats: []format.Format{
			&format.G711{PayloadTyp: 0, MULaw: true, SampleRate: 8000, ChannelCount: 1},
			&format.G711{PayloadTyp: 8, MULaw: false, SampleRate: 8000, ChannelCount: 1},
			&format.LPCM{PayloadTyp: 96, BitDepth: 16, SampleRate: 8000, ChannelCount: 1},
			&format.LPCM{PayloadTyp: 97, BitDepth: 16, SampleRate: 16000, ChannelCount: 1},
		},
	}
}

func NewTalkbackServer(hooks TalkbackHooks) (*TalkbackServer, error) {
	if hooks.Open == nil || hooks.SendAudio == nil || hooks.CloseAudio == nil {
		return nil, errors.New("talkback hooks are required")
	}
	var key [24]byte
	rand.Read(key[:])
	ctx, cancel := context.WithCancel(context.Background())
	t := &TalkbackServer{
		path:   hex.EncodeToString(key[:]),
		hooks:  hooks,
		ctx:    ctx,
		cancel: cancel,
	}
	t.srv = &rt.Server{
		Handler:        t,
		RTSPAddress:    "127.0.0.1:0",
		WriteTimeout:   3 * time.Second,
		WriteQueueSize: 64,
		Listen: func(_, addr string) (net.Listener, error) {
			l, err := net.Listen("tcp4", addr)
			if err == nil {
				t.url = "rtsp://" + l.Addr().String() + "/" + t.path
			}
			return l, err
		},
	}
	if err := t.srv.Start(); err != nil {
		cancel()
		return nil, err
	}
	t.stream = &rt.ServerStream{
		Server: t.srv,
		Desc: &description.Session{
			Medias: []*description.Media{backchannelMedia()},
		},
	}
	if err := t.stream.Initialize(); err != nil {
		t.Close()
		return nil, err
	}
	return t, nil
}

func (t *TalkbackServer) URL() string { return t.url }

func (t *TalkbackServer) Close() {
	t.once.Do(func() {
		t.cancel()
		if t.stream != nil {
			t.stream.Close()
		}
		if t.srv != nil {
			t.srv.Close()
		}
	})
}

func (t *TalkbackServer) validPath(path string) bool {
	return path == "/"+t.path
}

func (t *TalkbackServer) OnDescribe(c *rt.ServerHandlerOnDescribeCtx) (*base.Response, *rt.ServerStream, error) {
	if !t.validPath(c.Path) {
		return &base.Response{StatusCode: base.StatusNotFound}, nil, nil
	}
	return &base.Response{StatusCode: base.StatusOK}, t.stream, nil
}

func (t *TalkbackServer) OnAnnounce(c *rt.ServerHandlerOnAnnounceCtx) (*base.Response, error) {
	if !t.validPath(c.Path) {
		return &base.Response{StatusCode: base.StatusNotFound}, nil
	}
	return &base.Response{StatusCode: base.StatusOK}, nil
}

func (t *TalkbackServer) OnSetup(c *rt.ServerHandlerOnSetupCtx) (*base.Response, *rt.ServerStream, error) {
	if !t.validPath(c.Path) {
		return &base.Response{StatusCode: base.StatusNotFound}, nil, nil
	}
	return &base.Response{StatusCode: base.StatusOK}, t.stream, nil
}

func (t *TalkbackServer) OnPlay(c *rt.ServerHandlerOnPlayCtx) (*base.Response, error) {
	if !t.validPath(c.Path) {
		return &base.Response{StatusCode: base.StatusNotFound}, nil
	}
	return t.startSession(c.Session)
}

func (t *TalkbackServer) OnRecord(c *rt.ServerHandlerOnRecordCtx) (*base.Response, error) {
	if !t.validPath(c.Path) {
		return &base.Response{StatusCode: base.StatusNotFound}, nil
	}
	return t.startSession(c.Session)
}

func (t *TalkbackServer) OnSessionClose(c *rt.ServerHandlerOnSessionCloseCtx) {
	t.mu.Lock()
	if t.active != c.Session {
		t.mu.Unlock()
		return
	}
	stats := t.lastStats
	t.lastStats = ""
	// Keep ownership until the camera close command finishes.
	t.mu.Unlock()
	if stats != "" && t.hooks.Report != nil {
		t.hooks.Report(stats)
	}
	closeCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := t.hooks.CloseAudio(closeCtx); err != nil && t.hooks.Report != nil {
		t.hooks.Report("OG talkback close failed: " + err.Error())
	}
	t.mu.Lock()
	t.active = nil
	t.mu.Unlock()
}

func (t *TalkbackServer) startSession(sess *rt.ServerSession) (*base.Response, error) {
	t.mu.Lock()
	if t.playing || (t.active != nil && t.active != sess) {
		t.mu.Unlock()
		return &base.Response{StatusCode: base.StatusNotEnoughBandwidth}, nil
	}
	t.active = sess
	t.mu.Unlock()

	openCtx, cancel := context.WithTimeout(t.ctx, 5*time.Second)
	err := t.hooks.Open(openCtx)
	cancel()
	if err != nil {
		t.mu.Lock()
		if t.active == sess {
			t.active = nil
		}
		t.mu.Unlock()
		if t.hooks.Report != nil {
			t.hooks.Report("OG talkback open failed: " + err.Error())
		}
		return &base.Response{StatusCode: base.StatusServiceUnavailable}, nil
	}
	if t.hooks.Report != nil {
		t.hooks.Report("OG talkback opened")
	}

	enc, err := talkback.NewEncoder()
	if err != nil {
		t.mu.Lock()
		if t.active == sess {
			t.active = nil
		}
		t.mu.Unlock()
		closeCtx, closeCancel := context.WithTimeout(context.Background(), 3*time.Second)
		_ = t.hooks.CloseAudio(closeCtx)
		closeCancel()
		return &base.Response{StatusCode: base.StatusInternalServerError}, nil
	}

	var mu sync.Mutex
	var fb talkback.FrameBuffer
	timestampMS := uint64(time.Since(talkbackClockOrigin).Milliseconds())
	var rtpPkts, sentFrames int
	var up talkback.Upsampler

	sess.OnPacketRTPAny(func(_ *description.Media, forma format.Format, pkt *rtp.Packet) {
		mu.Lock()
		defer mu.Unlock()
		samples := decodeRTPTo16kPCM(forma, pkt.Payload, &up)
		rtpPkts++
		if rtpPkts == 1 && t.hooks.Report != nil {
			t.hooks.Report(fmt.Sprintf("OG talkback first rtp format=%T payload=%d samples=%d", forma, len(pkt.Payload), len(samples)))
		}
		if len(samples) == 0 {
			return
		}
		_ = fb.Push(samples, func(block []int16) error {
			amr, err := enc.Encode(block)
			if err != nil {
				return err
			}
			sendCtx, sendCancel := context.WithTimeout(t.ctx, 500*time.Millisecond)
			err = t.hooks.SendAudio(sendCtx, timestampMS, amr)
			sendCancel()
			if err == nil {
				sentFrames++
				if sentFrames == 1 && t.hooks.Report != nil {
					t.hooks.Report("OG talkback first amr frame queued")
				}
			}
			timestampMS += 20
			t.mu.Lock()
			t.lastStats = fmt.Sprintf("OG talkback stats rtp=%d amr40ms=%d", rtpPkts, sentFrames)
			t.mu.Unlock()
			return err
		})
	})

	return &base.Response{StatusCode: base.StatusOK}, nil
}

// decodeRTPTo16kPCM returns 16 kHz mono PCM, the rate announced to the OG speaker.
func decodeRTPTo16kPCM(forma format.Format, payload []byte, up *talkback.Upsampler) []int16 {
	if len(payload) == 0 {
		return nil
	}
	switch f := forma.(type) {
	case *format.G711:
		if f.ChannelCount > 1 || (f.SampleRate != 0 && f.SampleRate != 8000) {
			return nil
		}
		if f.MULaw {
			return up.Up2(talkback.DecodeULaw(payload))
		}
		return up.Up2(talkback.DecodeALaw(payload))
	case *format.LPCM:
		if f.BitDepth != 16 || f.ChannelCount > 1 || (f.SampleRate != 8000 && f.SampleRate != 16000) {
			return nil
		}
		pcm := talkback.DecodeL16BERaw(payload)
		if f.SampleRate == 8000 {
			return up.Up2(pcm)
		}
		return pcm
	default:
		return nil
	}
}
