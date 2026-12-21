package talkback

import (
	"context"
	"encoding/binary"
	"testing"
	"time"
)

func TestSessionIgnoresUnrelatedReply(t *testing.T) {
	s := NewSession()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- s.SetOpen(ctx, true) }()
	select {
	case header := <-s.Outbound():
		if len(header) != 28 || header[4] != 2 || header[5] != 1 || header[8] != 5 ||
			binary.LittleEndian.Uint32(header[12:16]) != 16000 {
			t.Fatalf("invalid AV format announcement: %x", header)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	var command []byte
	select {
	case command = <-s.Outbound():
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	seq := binary.LittleEndian.Uint32(command[32:36])
	reply := make([]byte, 24)
	copy(reply, []byte{255, 255, 255, 136})
	reply[9] = 0x32
	binary.LittleEndian.PutUint32(reply[12:], seq+1)
	s.Receive(reply)
	binary.LittleEndian.PutUint32(reply[12:], seq)
	s.Receive(reply)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
