package talkback

import "encoding/binary"

const microphoneCommand = 0x32

// MicrophoneCommand builds the inner speaker session command used by GW_GC1.
// The caller must still wrap it in the active session's transport envelope.
func MicrophoneCommand(sequence uint32, open bool) [37]byte {
	command := [37]byte{0xff, 0xff, 0xff, 0x88, 0, 3, 9}
	command[29] = microphoneCommand
	binary.LittleEndian.PutUint32(command[32:36], sequence)
	if open {
		command[36] = 1
	}
	return command
}

// MicrophoneReply reports the camera result only for the matching command.
func MicrophoneReply(packet []byte, sequence uint32) (result uint64, matches bool) {
	if len(packet) < 24 || binary.LittleEndian.Uint32(packet) != 0x88ffffff ||
		packet[9] != microphoneCommand || binary.LittleEndian.Uint32(packet[12:16]) != sequence {
		return 0, false
	}
	return binary.LittleEndian.Uint64(packet[16:24]), true
}

// AudioRecord holds one encoder output block containing two MR122 storage
// frames. The Wyze SDK counts encoder blocks and puts their lengths in a table.
func AudioRecord(timestampMS uint64, amr [64]byte) []byte {
	record := make([]byte, 28+2+len(amr))
	binary.LittleEndian.PutUint32(record[:4], 0x88ffffff)
	binary.LittleEndian.PutUint16(record[6:8], 1)
	binary.LittleEndian.PutUint64(record[20:28], timestampMS)
	binary.LittleEndian.PutUint16(record[28:30], uint16(len(amr)))
	copy(record[30:], amr[:])
	return record
}

// speakerHeader announces the encoder format before opening the speaker.
// Header type and fields follow avctl_start_enc_and_send and the GW_GC1 profile.
func speakerHeader() [28]byte {
	header := [28]byte{0xff, 0xff, 0xff, 0x88, 2, 1, 0, 0, 5, 7, 0, 1}
	binary.LittleEndian.PutUint32(header[12:16], 16000)
	binary.LittleEndian.PutUint16(header[16:18], 320)
	header[19] = 15
	binary.LittleEndian.PutUint32(header[20:24], 240)
	binary.LittleEndian.PutUint32(header[24:28], 320)
	return header
}
