package main
import "testing"
func TestCounter(t *testing.T){
 c:=&counter{}
 for _,p:=range [][]byte{{0,0},{1,0x67,0,0,0},{1},{0x68,0,0,1,0x65}}{c.Write(p)}
 if c.sps!=1 || c.pps!=1 || c.idr!=1 || c.bytes!=13{t.Fatalf("unexpected counters: %+v",c)}
}
