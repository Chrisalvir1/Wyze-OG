package talkback

import "testing"

func TestSpeakerFrame(t *testing.T) {
	encoder, err := NewEncoder()
	if err != nil {
		t.Fatal(err)
	}
	frame, err := encoder.Encode(make([]int16, 320))
	if err != nil || frame[0] != 0x3c || frame[32] != 0x3c {
		t.Fatalf("invalid MR122 frame: %v", err)
	}
}
