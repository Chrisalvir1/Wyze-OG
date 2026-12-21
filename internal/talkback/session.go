package talkback

import (
	"context"
	"errors"
	"sync/atomic"
)

type acknowledgement struct {
	sequence uint32
	result   uint64
}

// Session correlates speaker commands with replies on one active Gwell link.
type Session struct {
	out      chan []byte
	ack      chan acknowledgement
	pending  atomic.Uint32
	sequence atomic.Uint32
	busy     atomic.Bool
}

func NewSession() *Session {
	return &Session{out: make(chan []byte, 32), ack: make(chan acknowledgement, 1)}
}

func (s *Session) Outbound() <-chan []byte { return s.out }

// Receive runs on the Gwell receive loop and never blocks it.
func (s *Session) Receive(packet []byte) {
	sequence := s.pending.Load()
	if sequence == 0 {
		return
	}
	if result, ok := MicrophoneReply(packet, sequence); ok {
		select {
		case s.ack <- acknowledgement{sequence, result}:
		default:
		}
	}
}

func (s *Session) SetOpen(ctx context.Context, open bool) error {
	if !s.busy.CompareAndSwap(false, true) {
		return errors.New("speaker command already pending")
	}
	defer s.busy.Store(false)
	sequence := s.sequence.Add(1)
	if sequence == 0 {
		sequence = s.sequence.Add(1)
	}
	s.pending.Store(sequence)
	defer s.pending.Store(0)
	command := MicrophoneCommand(sequence, open)
	if err := ctx.Err(); err != nil {
		return err
	}
	if open {
		header := speakerHeader()
		select {
		case s.out <- header[:]:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	select {
	case s.out <- command[:]:
	case <-ctx.Done():
		return ctx.Err()
	}
	for {
		select {
		case reply := <-s.ack:
			if reply.sequence != sequence {
				continue
			}
			if reply.result != 0 {
				return errors.New("camera rejected speaker command")
			}
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// SendAudio queues an encoded 40 ms AMR-NB pair for outbound Gwell delivery.
func (s *Session) SendAudio(ctx context.Context, timestampMS uint64, amr [64]byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	record := AudioRecord(timestampMS, amr)
	select {
	case s.out <- record:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
