package stream

import "testing"

func TestNALUnits(t *testing.T) {
 data := []byte{0,0,0,1,0x67,0x22,0,0,1,0x65,0x33}
 units, err := NALUnits(data)
 if err != nil || len(units)!=2 || IsIDR(units[0]) || !IsIDR(units[1]) { t.Fatalf("unexpected units %x: %v",units,err) }
 units[1][1] = 0x44
 if data[len(data)-1]!=0x44 { t.Fatal("expected zero-copy slice") }
}

func TestMalformed(t *testing.T) {
 for _, data := range [][]byte{nil,{0,0,1},{0x65,0x12}} {
  if _,err := NALUnits(data); err==nil { t.Fatalf("accepted %x",data) }
 }
}
