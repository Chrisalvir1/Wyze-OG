package stream
import("bytes";"testing")
func TestStartWriterSplit(t *testing.T){
 var b bytes.Buffer
 w:=NewStartWriter(&b)
 for _,p:=range [][]byte{{255,255,255,136,0},{0,1,0x65,7,0,0},{0,1},{0x67,0x64,0,0,3,1,0},{0,1,0x68,9,0,0},{1,0x65,3}}{if _,err:=w.Write(p);err!=nil{t.Fatal(err)}}
 want:=[]byte{0,0,0,1,0x67,0x64,0,0,3,1,0,0,0,1,0x68,9,0,0,0,1,0x65,3}
 if !bytes.Equal(b.Bytes(),want){t.Fatalf("unexpected normalized bytes %x",b.Bytes())}
}
