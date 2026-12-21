package hoststream

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/Chrisalvir1/Wyze-OG/internal/gwellbridge"
	rt "github.com/bluenviron/gortsplib/v4"
	"github.com/bluenviron/gortsplib/v4/pkg/base"
	"github.com/bluenviron/gortsplib/v4/pkg/description"
	"github.com/bluenviron/gortsplib/v4/pkg/format"
	"github.com/bluenviron/mediacommon/v2/pkg/codecs/h264"
)

// AVSource is private to one camera. Only the host needs its random URL.
type AVSource struct {
	srv       *rt.Server
	path, url string
	cancel    context.CancelFunc
	once      sync.Once
	mu        sync.Mutex
	stream    *rt.ServerStream
	ready     chan struct{}
	done      <-chan struct{}
	start     func()
	talk      *TalkbackServer
	bcSess    map[*rt.ServerSession]bool
}

func NewAV(run Run, report func(string)) (*AVSource, error) {
	return NewAVWithTalkback(run, report, nil)
}

func NewAVWithTalkback(run Run, report func(string), talk *TalkbackServer) (*AVSource, error) {
	if run == nil {
		return nil, errors.New("missing camera")
	}
	var key [24]byte
	rand.Read(key[:])
	ctx, cancel := context.WithCancel(context.Background())
	s := &AVSource{
		path:   hex.EncodeToString(key[:]),
		done:   ctx.Done(),
		cancel: cancel,
		ready:  make(chan struct{}),
		talk:   talk,
		bcSess: map[*rt.ServerSession]bool{},
	}
	s.start = sync.OnceFunc(func() { go s.loop(ctx, run, report) })
	s.srv = &rt.Server{Handler: s, RTSPAddress: "127.0.0.1:0", WriteTimeout: 3 * time.Second, WriteQueueSize: 512,
		Listen: func(_, addr string) (net.Listener, error) {
			l, e := net.Listen("tcp4", addr)
			if e == nil {
				s.url = "rtsp://" + l.Addr().String() + "/" + s.path
			}
			return l, e
		}}
	if e := s.srv.Start(); e != nil {
		cancel()
		return nil, e
	}
	return s, nil
}
func (s *AVSource) URL() string { return s.url }
func (s *AVSource) Close()      { s.once.Do(func() { s.cancel(); s.srv.Close() }) }
func (s *AVSource) lookup(path string) (*base.Response, *rt.ServerStream, error) {
	if path != "/"+s.path {
		return &base.Response{StatusCode: 404}, nil, nil
	}
	s.start()
	s.mu.Lock()
	ready := s.ready
	s.mu.Unlock()
	select {
	case <-s.done:
		return &base.Response{StatusCode: 503}, nil, nil
	case <-ready:
	case <-time.After(12 * time.Second):
		return &base.Response{StatusCode: 503}, nil, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stream == nil {
		return &base.Response{StatusCode: 503}, nil, nil
	}
	return &base.Response{StatusCode: 200}, s.stream, nil
}
func (s *AVSource) OnDescribe(c *rt.ServerHandlerOnDescribeCtx) (*base.Response, *rt.ServerStream, error) {
	return s.lookup(c.Path)
}
func (s *AVSource) OnSetup(c *rt.ServerHandlerOnSetupCtx) (*base.Response, *rt.ServerStream, error) {
	res, st, err := s.lookup(c.Path)
	if err == nil && res != nil && res.StatusCode == base.StatusOK && st != nil && s.talk != nil && c.Request != nil && c.Request.URL != nil {
		if strings.HasSuffix(c.Request.URL.Path, "/trackID=2") {
			s.mu.Lock()
			s.bcSess[c.Session] = true
			s.mu.Unlock()
		}
	}
	return res, st, err
}
func (s *AVSource) OnPlay(c *rt.ServerHandlerOnPlayCtx) (*base.Response, error) {
	if s.talk != nil {
		s.mu.Lock()
		isBC := s.bcSess[c.Session]
		s.mu.Unlock()
		if isBC {
			return s.talk.startSession(c.Session)
		}
	}
	return &base.Response{StatusCode: 200}, nil
}
func (s *AVSource) OnSessionClose(c *rt.ServerHandlerOnSessionCloseCtx) {
	s.mu.Lock()
	delete(s.bcSess, c.Session)
	s.mu.Unlock()
	if s.talk != nil {
		s.talk.OnSessionClose(c)
	}
}
func (s *AVSource) loop(ctx context.Context, run Run, log func(string)) {
	var attempt int
	gwellbridge.Supervise(ctx, gwellbridge.Policy{Initial: time.Second, Maximum: 30 * time.Second, ResetAfter: time.Minute}, func(ctx context.Context) (gwellbridge.Result, error) {
		attempt++
		v := &format.H264{PayloadTyp: 96, PacketizationMode: 1}
		a := &format.G711{PayloadTyp: 97, MULaw: true, SampleRate: 16000, ChannelCount: 1}
		ve, e := v.CreateEncoder()
		if e != nil {
			return gwellbridge.Result{Permanent: true}, e
		}
		ae, e := a.CreateEncoder()
		if e != nil {
			return gwellbridge.Result{Permanent: true}, e
		}
		vm := &description.Media{Type: description.MediaTypeVideo, Formats: []format.Format{v}}
		am := &description.Media{Type: description.MediaTypeAudio, Formats: []format.Format{a}}
		var st *rt.ServerStream
		var first, last time.Time
		var video, audio, bytes int
		var lastMic, lastVideo uint64
		started := time.Now()
		next := started.Add(15 * time.Second)
		w := &avReader{}
		stats := func(stage string) {
			if log != nil {
				log(fmt.Sprintf("OG stage=%s attempt=%d elapsed_ms=%d video=%d audio320=%d bytes=%d invalid=%d", stage, attempt, time.Since(started).Milliseconds(), video, audio, bytes, w.invalid))
			}
		}
		w.emit = func(mic bool, us uint64, b []byte) error {
			bytes += len(b)
			if time.Now().After(next) {
				stats("media")
				next = time.Now().Add(time.Minute)
			}
			if mic {
				if us <= lastMic {
					return nil
				}
				lastMic = us
				audio++
				if st == nil {
					return nil
				}
				packets, err := ae.Encode(b)
				if err != nil {
					return err
				}
				for _, p := range packets {
					p.Timestamp += uint32(us * 16 / 1000)
					if err = st.WritePacketRTP(am, p); err != nil {
						return err
					}
				}
				return nil
			}
			if us <= lastVideo {
				return nil
			}
			lastVideo = us
			var au h264.AnnexB
			if au.Unmarshal(b) != nil {
				w.invalid++
				return nil
			}
			var sps, pps []byte
			idr := false
			for _, n := range au {
				if len(n) == 0 || n[0]&128 != 0 || n[0]&31 > 23 || n[0]&31 == 0 {
					w.invalid++
					return nil
				}
				switch n[0] & 31 {
				case 7:
					sps = n
				case 8:
					pps = n
				case 5:
					idr = true
				}
			}
			if st == nil {
				if len(sps) < 4 || len(pps) < 2 || !idr || audio < 2 {
					return nil
				}
				v.SafeSetParams(sps, pps)
				medias := []*description.Media{vm, am}
				if s.talk != nil {
					medias = append(medias, backchannelMedia())
				}
				stream := &rt.ServerStream{Server: s.srv, Desc: &description.Session{Medias: medias}}
				if err := stream.Initialize(); err != nil {
					return err
				}
				st = stream
				s.mu.Lock()
				s.stream = st
				close(s.ready)
				s.mu.Unlock()
				first = time.Now()
				stats("ready")
			}
			video++
			last = time.Now()
			packets, err := ve.Encode(au)
			if err != nil {
				return err
			}
			for _, p := range packets {
				p.Timestamp += uint32(us * 90 / 1000)
				if err = st.WritePacketRTP(vm, p); err != nil {
					return err
				}
			}
			return nil
		}
		child, stop := context.WithCancel(ctx)
		watchdog := time.AfterFunc(45*time.Second, stop)
		emit := w.emit
		w.emit = func(m bool, t uint64, b []byte) error {
			before := video
			err := emit(m, t, b)
			if video > before {
				watchdog.Reset(15 * time.Second)
			}
			return err
		}
		stats("opening")
		e = run(child, w)
		expired := child.Err() != nil && ctx.Err() == nil
		watchdog.Stop()
		stop()
		if st != nil {
			s.mu.Lock()
			s.stream = nil
			s.ready = make(chan struct{})
			s.mu.Unlock()
			st.Close()
		}
		if expired {
			stats("media_timeout")
		} else if e != nil {
			stats("error")
		} else {
			stats("ended")
		}
		return gwellbridge.Result{HealthyFor: last.Sub(first)}, e
	})
}

// KCP delivers fragments. Consume lengths only at record boundaries.
// The audio timestamp belongs to the first length-prefixed block.
type avReader struct {
	pending []byte
	invalid int
	emit    func(bool, uint64, []byte) error
}

func (w *avReader) Write(p []byte) (int, error) {
	n := len(p)
	if n > 1<<20 {
		return 0, errors.New("oversize fragment")
	}
	w.pending = append(w.pending, p...)
	for len(w.pending) >= 28 {
		b := w.pending
		le := binary.LittleEndian
		count := int(le.Uint16(b[6:]))
		size := int(le.Uint32(b[8:]))
		if le.Uint32(b) != 0x88ffffff || count > 16 || size > 2<<20 || count+size == 0 {
			w.invalid++
			w.pending = nil
			break
		}
		end := 28 + 322*count + size
		if len(b) < end {
			break
		}
		at := 28
		for i := 0; i < count; i++ {
			if le.Uint16(b[at:]) != 320 {
				w.invalid++
				w.pending = nil
				return n, nil
			}
			at += 322
		}
		for i := 0; i < count; i++ {
			off := 30 + i*322
			if e := w.emit(true, le.Uint64(b[20:])+uint64(i)*20000, b[off:off+320]); e != nil {
				return 0, e
			}
		}
		if size > 0 {
			if e := w.emit(false, le.Uint64(b[12:]), b[at:end]); e != nil {
				return 0, e
			}
		}
		w.pending = b[end:]
	}
	return n, nil
}
