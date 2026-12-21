package hoststream

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var testGOP = []byte{0, 0, 0, 1, 0x67, 0x11, 0, 0, 0, 1, 0x68, 0x22, 0, 0, 0, 1, 0x65, 0x33}

func TestSharedProducerSurvivesReaders(t *testing.T) {
	var starts atomic.Int32
	stopped := make(chan struct{})
	s, err := NewShared(func(ctx context.Context, w io.Writer) error {
		starts.Add(1)
		defer close(stopped)
		ticker := time.NewTicker(20 * time.Millisecond)
		defer ticker.Stop()
		for {
			if _, e := w.Write(testGOP); e != nil {
				return e
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-ticker.C:
			}
		}
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	c := http.Client{Timeout: 4 * time.Second}
	open := func() *http.Response {
		r, e := c.Get(s.URL())
		if e != nil {
			t.Fatal(e)
		}
		if r.StatusCode != 200 {
			r.Body.Close()
			t.Fatal(r.StatusCode)
		}
		b := make([]byte, len(testGOP))
		if _, e = io.ReadFull(r.Body, b); e != nil || !bytes.Equal(b, testGOP) {
			r.Body.Close()
			t.Fatalf("invalid start %x %v", b, e)
		}
		return r
	}
	a, b := open(), open()
	a.Body.Close()
	if _, err := io.ReadFull(b.Body, make([]byte, len(testGOP))); err != nil {
		t.Fatal(err)
	}
	b.Body.Close()
	time.Sleep(100 * time.Millisecond)
	d := open()
	d.Body.Close()
	if starts.Load() != 1 {
		t.Fatal("reader churn restarted upstream", starts.Load())
	}
	s.Close()
	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Fatal("producer did not stop")
	}
}
func TestSharedProducerRecovers(t *testing.T) {
	var starts atomic.Int32
	reports := make(chan string, 8)
	s, e := NewShared(func(ctx context.Context, w io.Writer) error {
		if starts.Add(1) == 1 {
			if _, err := w.Write(testGOP); err != nil {
				return err
			}
			return errors.New("synthetic failure with private-token")
		}
		_, err := w.Write(testGOP)
		if err != nil {
			return err
		}
		<-ctx.Done()
		return ctx.Err()
	}, func(message string) { reports <- message })
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	c := http.Client{Timeout: 4 * time.Second}
	a, e := c.Get(s.URL())
	if e != nil {
		t.Fatal(e)
	}
	if a.StatusCode != 200 {
		a.Body.Close()
		t.Fatal(a.StatusCode)
	}
	first := make([]byte, len(testGOP))
	if _, e = io.ReadFull(a.Body, first); e != nil || !bytes.Equal(first, testGOP) {
		a.Body.Close()
		t.Fatalf("first attempt data %x %v", first, e)
	}
	a.Body.Close()
	var ended string
	deadline := time.After(time.Second)
	for ended == "" {
		select {
		case message := <-reports:
			if strings.Contains(message, "upstream ended") {
				ended = message
			}
		case <-deadline:
			t.Fatal("missing upstream end diagnostic")
		}
	}
	if !strings.Contains(ended, "attempt=1") || !strings.Contains(ended, "output_bytes=18") || !strings.Contains(ended, "writes=1") || !strings.Contains(ended, "result=error") {
		t.Fatalf("incomplete safe diagnostic: %s", ended)
	}
	if strings.Contains(ended, "private-token") {
		t.Fatalf("upstream error leaked into diagnostic: %s", ended)
	}
	b, e := c.Get(s.URL())
	if e != nil {
		t.Fatal(e)
	}
	defer b.Body.Close()
	if b.StatusCode != 200 {
		t.Fatal(b.StatusCode)
	}
	got := make([]byte, len(testGOP))
	if _, e = io.ReadFull(b.Body, got); e != nil || !bytes.Equal(got, testGOP) {
		t.Fatalf("recovery data %x %v", got, e)
	}
	if starts.Load() != 2 {
		t.Fatal(starts.Load())
	}
}
