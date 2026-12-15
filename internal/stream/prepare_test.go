package stream
import (
 "bytes"
 "testing"
)
func TestPrepareAnnexB(t *testing.T){
 raw:=[]byte{255,255,255,136,0,0,1,0x65,0x99,0,0,1,0x67,0x64,0,0,3,1,0,0,0,1,0x68,0x12,0,0,1,0x65,0x34}
 want:=[]byte{0,0,0,1,0x67,0x64,0,0,3,1,0,0,0,1,0x68,0x12,0,0,0,1,0x65,0x34}
 out,s,err:=PrepareAnnexB(raw)
 if err!=nil || !bytes.Equal(out,want) || s.LeadingBytes!=9 || s.Expanded!=2 || s.SPS!=1 || s.PPS!=1 || s.IDR!=1{t.Fatalf("bad normalization: %x %+v %v",out,s,err)}
}
func TestPrepareRejectMissingParameterSets(t *testing.T){
 for _,b:=range [][]byte{nil,{255,255,255,136},{0,0,1,0x67,1},{0,0,1,0x65,1}}{
  if _,_,err:=PrepareAnnexB(b);err==nil{t.Fatal("accepted incomplete sample")}
 }
}
