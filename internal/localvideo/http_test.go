package localvideo

import (
 "bytes"
 "context"
 "io"
 "net/http"
 "testing"
 "time"
)

func TestExactBytesAndSingleReader(t *testing.T){
 e,err:=New()
 if err!=nil{t.Fatal(err)}
 defer e.Close()
 c:=&http.Client{Timeout:5*time.Second}
 res,err:=c.Get(e.URL())
 if err!=nil{t.Fatal(err)}
 defer res.Body.Close()
 if res.StatusCode!=200{t.Fatal(res.StatusCode)}
 ctx,cancel:=context.WithTimeout(context.Background(),time.Second);defer cancel()
 if err=e.Wait(ctx);err!=nil{t.Fatal(err)}
 data:=[]byte{0,0,0,1,0x67,1,2,0,0,1,0x65,3}
 if n,err:=e.Write(data);err!=nil || n!=len(data){t.Fatal(n,err)}
 data[0]=99
 second,err:=c.Get(e.URL());if err!=nil{t.Fatal(err)}
 second.Body.Close()
 if second.StatusCode!=409{t.Fatal("second reader accepted")}
 e.Finish()
 b,err:=io.ReadAll(res.Body)
 if err!=nil || !bytes.Equal(b,[]byte{0,0,0,1,0x67,1,2,0,0,1,0x65,3}){t.Fatal("incorrect output",err)}
}
func TestWrongPathAndCrossOrigin(t *testing.T){
 e,err:=New();if err!=nil{t.Fatal(err)};defer e.Close()
 c:=&http.Client{Timeout:time.Second}
 r,err:=http.NewRequest("GET",e.URL(),nil);if err!=nil{t.Fatal(err)}
 r.Header.Set("Origin","https://example.invalid")
 res,err:=c.Do(r);if err!=nil{t.Fatal(err)};res.Body.Close()
 if res.StatusCode!=403{t.Fatal(res.StatusCode)}
 res,err=c.Get("http://"+e.listener.Addr().String()+"/invalid");if err!=nil{t.Fatal(err)};res.Body.Close()
 if res.StatusCode!=404{t.Fatal(res.StatusCode)}
}
func TestSlowReaderBound(t *testing.T){
 e:=&Endpoint{queue:make(chan []byte,1),done:make(chan struct{}),claimed:true}
 if _,err:=e.Write([]byte{1});err!=nil{t.Fatal(err)}
 if _,err:=e.Write([]byte{2});err!=ErrSlowReader{t.Fatal("unbounded queue")}
 if _,err:=e.Write([]byte{3});err!=io.ErrClosedPipe{t.Fatal("stream not terminated")}
}
