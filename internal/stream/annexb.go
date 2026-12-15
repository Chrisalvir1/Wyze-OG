package stream

import "errors"

// NALUnits splits a complete Annex B access unit without copying video bytes.
// Callers must retain the input until they finish using the returned slices.
func NALUnits(data []byte) ([][]byte, error) {
 var out [][]byte
 start := -1
 for i := 0; i < len(data); {
  n := prefix(data[i:])
  if n == 0 { i++; continue }
  if start >= 0 && i > start { out = append(out, data[start:i]) }
  start = i+n
  i += n
 }
 if start >= 0 && start < len(data) { out = append(out, data[start:]) }
 if len(out) == 0 { return nil, errors.New("no Annex B NAL units") }
 return out, nil
}

func prefix(data []byte) int {
 if len(data) >= 4 && data[0] == 0 && data[1] == 0 && data[2] == 0 && data[3] == 1 { return 4 }
 if len(data) >= 3 && data[0] == 0 && data[1] == 0 && data[2] == 1 { return 3 }
 return 0
}

// IsIDR reports whether a non-empty H.264 NAL unit is an IDR slice.
func IsIDR(nal []byte) bool { return len(nal)>0 && nal[0]&0x1f == 5 }
