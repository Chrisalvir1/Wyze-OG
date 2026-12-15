package hoststream
import("bytes";"context";"io";"net/http";"testing";"time")
func TestPersistentSource(t *testing.T){
 s,err:=New(func(_ context.Context,w io.Writer)error{_,err:=w.Write([]byte{255,255,255,136,0,0,1,0x67,1,0,0,1,0x68,2});return err})
 if err!=nil{t.Fatal(err)};defer s.Close()
 c:=http.Client{Timeout:3*time.Second}
 for i:=0;i<2;i++{r,err:=c.Get(s.URL());if err!=nil{t.Fatal(err)};b,err:=io.ReadAll(r.Body);r.Body.Close();if err!=nil || r.StatusCode!=200 || !bytes.Equal(b,[]byte{0,0,0,1,0x67,1,0,0,0,1,0x68,2}){t.Fatal("source returned invalid video",r.StatusCode,err,b)}}
}
