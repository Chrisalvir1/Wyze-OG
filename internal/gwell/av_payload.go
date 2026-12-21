package gwell

import (
	"encoding/binary"
	"errors"
)

// buildAVPayload wraps a viewer AV message using the active session key.
func buildAVPayload(key *RC5Key, payload []byte) ([]byte, error) {
	if key == nil || len(payload) == 0 || len(payload) > 65531 {
		return nil, errors.New("invalid viewer AV payload or session key")
	}
	packet := make([]byte, 4+len(payload))
	packet[0], packet[1] = 0x04, 0x02
	binary.LittleEndian.PutUint16(packet[2:], uint16(len(packet)))
	copy(packet[4:], payload)
	for offset := 4; offset+8 <= len(packet); offset += 8 {
		key.EncryptBlock(packet[offset : offset+8])
	}
	return packet, nil
}
