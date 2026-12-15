package gwellbridge

import (
 "io"
 "testing"
)

func TestRejectInvalidConfig(t *testing.T) {
 for _, c := range []Config{
  {},
  {LANIP:"8.8.8.8",DeviceID:"camera",AccessID:"1",AccessToken:"bad"},
  {LANIP:"192.168.1.10",DeviceID:"camera",AccessID:"1",AccessToken:"bad"},
 } {
  if s,err:=New(c,io.Discard); err==nil || s!=nil { t.Fatal("invalid configuration accepted") }
 }
}
