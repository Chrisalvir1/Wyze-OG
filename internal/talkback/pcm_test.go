package talkback

import (
	"encoding/binary"
	"testing"
)

func TestAudioRecordAndPCMFrameBuffer(t *testing.T) {
	enc, err := NewEncoder()
	if err != nil {
		t.Fatal(err)
	}
	fb := &FrameBuffer{}
	pcm := DecodeULaw(make([]byte, 320))
	if len(pcm) != 320 {
		t.Fatalf("unexpected decoded length: %d", len(pcm))
	}
	var count int
	err = fb.Push(pcm, func(block []int16) error {
		amr, err := enc.Encode(block)
		if err != nil {
			return err
		}
		rec := AudioRecord(40000, amr)
		if len(rec) != 94 || binary.LittleEndian.Uint32(rec[:4]) != 0x88ffffff ||
			binary.LittleEndian.Uint16(rec[6:8]) != 1 ||
			binary.LittleEndian.Uint64(rec[20:28]) != 40000 ||
			binary.LittleEndian.Uint16(rec[28:30]) != 64 || [64]byte(rec[30:]) != amr {
			t.Fatalf("unexpected audio record header: len=%d", len(rec))
		}
		count++
		return nil
	})
	if err != nil || count != 1 {
		t.Fatalf("count=%d err=%v", count, err)
	}
}
