package hoststream

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Chrisalvir1/Wyze-OG/internal/stream"
)

// One upstream per camera, independent of HTTP reader lifetimes.
// Slow readers are disconnected rather than blocking the producer.
type sharedProducer struct {
	ctx     context.Context
	run     Run
	report  func(string)
	mu      sync.Mutex
	once    sync.Once
	readers map[chan []byte]struct{}
}

func newSharedProducer(ctx context.Context, run Run, report func(string)) *sharedProducer {
	return &sharedProducer{ctx: ctx, run: run, report: report, readers: make(map[chan []byte]struct{})}
}
func (p *sharedProducer) subscribe() (chan []byte, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.ctx.Err() != nil || len(p.readers) >= 8 {
		return nil, false
	}
	q := make(chan []byte, 128)
	p.readers[q] = struct{}{}
	p.once.Do(func() { go p.loop() })
	return q, true
}
func (p *sharedProducer) remove(q chan []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, ok := p.readers[q]; ok {
		delete(p.readers, q)
		close(q)
	}
}
func (p *sharedProducer) endReaders() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for q := range p.readers {
		delete(p.readers, q)
		close(q)
	}
}
func (p *sharedProducer) Write(b []byte) (int, error) {
	if err := p.ctx.Err(); err != nil {
		return 0, err
	}
	total := len(b)
	for len(b) > 0 {
		n := len(b)
		if n > 64*1024 {
			n = 64 * 1024
		}
		chunk := append([]byte(nil), b[:n]...)
		b = b[n:]
		p.mu.Lock()
		for q := range p.readers {
			select {
			case q <- chunk:
			default:
				delete(p.readers, q)
				close(q)
			}
		}
		p.mu.Unlock()
	}
	return total, nil
}
func (p *sharedProducer) notify(msg string) {
	if p.report != nil {
		p.report(msg)
	}
}

type attemptWriter struct {
	dst    io.Writer
	bytes  atomic.Uint64
	writes atomic.Uint64
}

func (w *attemptWriter) Write(b []byte) (int, error) {
	n, err := w.dst.Write(b)
	if n > 0 {
		w.bytes.Add(uint64(n))
		w.writes.Add(1)
	}
	return n, err
}
func (p *sharedProducer) loop() {
	defer p.endReaders()
	delay := time.Second
	attempt := uint64(0)
	for p.ctx.Err() == nil {
		attempt++
		started := time.Now()
		p.notify(fmt.Sprintf("Wyze OG upstream connecting (attempt=%d)", attempt))
		stats := &attemptWriter{dst: p}
		err := p.run(p.ctx, stats)
		duration := time.Since(started)
		// Close the old byte stream; do not splice unrelated encoder sessions.
		p.endReaders()
		if p.ctx.Err() != nil {
			return
		}
		// Report timing and output volume without exposing errors that may contain secrets.
		result := "clean"
		if err != nil {
			result = "error"
		}
		p.notify(fmt.Sprintf("Wyze OG upstream ended (attempt=%d duration_ms=%d output_bytes=%d writes=%d result=%s); reconnecting", attempt, duration.Milliseconds(), stats.bytes.Load(), stats.writes.Load(), result))
		if duration >= time.Minute {
			delay = time.Second
		}
		timer := time.NewTimer(delay)
		select {
		case <-p.ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		if delay < 30*time.Second {
			delay *= 2
			if delay > 30*time.Second {
				delay = 30 * time.Second
			}
		}
	}
}
func (s *Source) handleShared(w http.ResponseWriter, r *http.Request) {
	q, ok := s.shared.subscribe()
	if !ok {
		http.Error(w, "source unavailable", 503)
		return
	}
	defer s.shared.remove(q)
	w.Header().Set("Content-Type", "video/h264")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	sink := &responseSink{w: w, ctl: http.NewResponseController(w)}
	gate := stream.NewStartWriter(sink)
	timer := time.NewTimer(60 * time.Second)
	defer timer.Stop()
	first := timer.C
	for {
		select {
		case <-r.Context().Done():
			return
		case <-first:
			if !sink.started {
				http.Error(w, "no camera video", 503)
				return
			}
		case b, ok := <-q:
			if !ok {
				if !sink.started && r.Context().Err() == nil {
					http.Error(w, "camera session ended", 503)
				}
				return
			}
			if _, err := gate.Write(b); err != nil {
				if !sink.started && r.Context().Err() == nil {
					http.Error(w, "camera video unavailable", 503)
				}
				return
			}
			if sink.started && first != nil {
				timer.Stop()
				first = nil
			}
		}
	}
}

var _ io.Writer = (*sharedProducer)(nil)
