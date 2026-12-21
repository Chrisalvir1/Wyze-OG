package talkback

import "encoding/binary"

// DecodeULaw converts G.711 mu-law bytes to 16-bit linear PCM samples.
func DecodeULaw(b []byte) []int16 {
	out := make([]int16, len(b))
	for i, u := range b {
		u = ^u
		sign := u & 0x80
		exp := (u >> 4) & 0x07
		mant := int16(u & 0x0f)
		sample := ((mant << 3) + 0x84) << exp
		sample -= 0x84
		if sign != 0 {
			out[i] = -sample
		} else {
			out[i] = sample
		}
	}
	return out
}

// DecodeALaw converts G.711 A-law bytes to 16-bit linear PCM samples.
func DecodeALaw(b []byte) []int16 {
	out := make([]int16, len(b))
	for i, a := range b {
		a ^= 0x55
		sign := a & 0x80
		exp := (a >> 4) & 0x07
		mant := int16(a & 0x0f)
		var sample int16
		if exp == 0 {
			sample = (mant << 4) + 8
		} else {
			sample = ((mant << 4) + 0x108) << (exp - 1)
		}
		if sign == 0 {
			out[i] = -sample
		} else {
			out[i] = sample
		}
	}
	return out
}

// DecodeL16BE decodes big-endian 16-bit mono PCM, decimating 16 kHz to 8 kHz.
func DecodeL16BE(b []byte, sampleRate int) []int16 {
	n := len(b) / 2
	if sampleRate == 16000 {
		out := make([]int16, 0, n/2)
		for i := 0; i+1 < n; i += 2 {
			s0 := int32(int16(binary.BigEndian.Uint16(b[i*2 : i*2+2])))
			s1 := int32(int16(binary.BigEndian.Uint16(b[(i+1)*2 : (i+1)*2+2])))
			out = append(out, int16((s0+s1)/2))
		}
		return out
	}
	out := make([]int16, n)
	for i := 0; i < n; i++ {
		out[i] = int16(binary.BigEndian.Uint16(b[i*2 : i*2+2]))
	}
	return out
}

// DecodeL16BERaw decodes big-endian 16-bit mono PCM without resampling.
func DecodeL16BERaw(b []byte) []int16 {
	out := make([]int16, len(b)/2)
	for i := range out {
		out[i] = int16(binary.BigEndian.Uint16(b[i*2 : i*2+2]))
	}
	return out
}

// Upsampler doubles the sample rate (8 kHz to 16 kHz) with linear interpolation,
// keeping the previous sample across packets.
type Upsampler struct{ prev int16 }

func (u *Upsampler) Up2(in []int16) []int16 {
	out := make([]int16, 0, len(in)*2)
	for _, s := range in {
		out = append(out, int16((int32(u.prev)+int32(s))/2), s)
		u.prev = s
	}
	return out
}

// FrameBuffer accumulates 16 kHz mono PCM samples into 320-sample (20 ms) blocks.
// The GW_GC1 speaker header announces 16 kHz and 320 samples per block, and the
// block is encoded as two 160-sample AMR-NB MR122 frames.
type FrameBuffer struct {
	buf []int16
}

func (f *FrameBuffer) Push(samples []int16, emit func([]int16) error) error {
	f.buf = append(f.buf, samples...)
	for len(f.buf) >= 320 {
		if err := emit(f.buf[:320]); err != nil {
			return err
		}
		copy(f.buf, f.buf[320:])
		f.buf = f.buf[:len(f.buf)-320]
	}
	return nil
}

func (f *FrameBuffer) Reset() { f.buf = f.buf[:0] }
