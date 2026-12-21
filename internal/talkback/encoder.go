// Package talkback encodes speaker audio for the Wyze OG.
package talkback

import (
	"errors"

	amr "github.com/VoiceBlender/goamr-nb"
)

// Encoder retains speech codec state for one speaker session.
type Encoder struct{ codec *amr.Encoder }

func NewEncoder() (*Encoder, error) {
	codec, err := amr.NewEncoder(amr.EncoderConfig{Mode: amr.Mode1220, OctetAligned: true})
	if err != nil {
		return nil, err
	}
	return &Encoder{codec: codec}, nil
}

// Encode accepts two consecutive 20 ms frames of mono PCM at 8 kHz.
// It returns two AMR storage frames without the RTP codec mode request byte.
func (e *Encoder) Encode(pcm []int16) ([64]byte, error) {
	var output [64]byte
	if len(pcm) != 320 {
		return output, errors.New("expected 320 mono PCM samples")
	}
	for i := 0; i < 2; i++ {
		payload, err := e.codec.Encode(pcm[i*160 : (i+1)*160])
		if err != nil {
			return output, err
		}
		if len(payload) != 33 || payload[1] != 0x3c {
			return output, errors.New("unexpected AMR-NB frame")
		}
		copy(output[i*32:], payload[1:])
	}
	return output, nil
}
