package main
import (
 "testing"
 "bytes"
 "io"
)
func TestCounter(t *testing.T){
 c:=&counter{}
 for _,p:=range [][]byte{{0,0},{1,0x67,0,0,0},{1},{0x68,0,0,1,0x65}}{c.Write(p)}
 if c.sps!=1 || c.pps!=1 || c.idr!=1 || c.bytes!=13{t.Fatalf("unexpected counters: %+v",c)}
}

func TestCounterOutput(t *testing.T){
 var b bytes.Buffer
 c:=&counter{output:&b}
 data:=[]byte{0,0,1,0x67,9,8,7}
 n,err:=c.Write(data)
 if err!=nil || n!=len(data) || !bytes.Equal(b.Bytes(),data) || c.sps!=1 {t.Fatal("sample bytes altered")}
}
type shortWriter struct{}
func(shortWriter)Write(p []byte)(int,error){return 0,nil}
func TestCounterOutputFailure(t *testing.T){
 c:=&counter{output:shortWriter{}}
 if _,err:=c.Write([]byte{1});err!=io.ErrShortWrite{t.Fatal("missing short write error")}
 if _,err:=c.Write([]byte{2});err!=io.ErrShortWrite{t.Fatal("error not retained")}
}
