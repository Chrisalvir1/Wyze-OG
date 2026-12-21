package gwell

import (
	"bytes"
	"testing"

	"github.com/Chrisalvir1/Wyze-OG/internal/talkback"
)

func TestViewerAVEnvelopePreservesSpeakerCommand(t *testing.T) {
	key := NewPasswordKey()
	command := talkback.MicrophoneCommand(42, true)
	packet, err := buildAVPayload(key, command[:])
	if err != nil {
		t.Fatal(err)
	}
	if got := DecryptMTPPayload(packet, key, "AV"); !bytes.Equal(got, command[:]) {
		t.Fatal("viewer AV round trip changed the command")
	}
}

func TestViewerReplyAcceptsUserDataEnvelope(t *testing.T) {
	key := NewPasswordKey()
	reply := make([]byte, 24)
	copy(reply, []byte{0xff, 0xff, 0xff, 0x88})
	reply[9], reply[12] = 0x32, 42
	packet, err := buildAVPayload(key, reply)
	if err != nil {
		t.Fatal(err)
	}
	packet[0] = 2
	called := false
	session := &Session{cfg: SessionConfig{ViewerReply: func(payload []byte) {
		result, matches := talkback.MicrophoneReply(payload, 42)
		called = result == 0 && matches
	}}}
	if !session.deliverViewerReply(DecryptMTPPayload(packet, key, "VIEWER")) || !called {
		t.Fatal("speaker acknowledgement was dropped")
	}
}
