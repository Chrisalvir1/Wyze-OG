package hoststream
import("bytes";"context";"io";"net/http";"sync";"testing";"time")
func TestIndependentSources(t *testing.T){
 makeSource:=func(mark byte)*Source{
  s,err:=New(func(_ context.Context,w io.Writer)error{_,e:=w.Write([]byte{0,0,1,0x67,mark,0,0,1,0x68,mark});return e})
  if err!=nil{t.Fatal(err)}
  t.Cleanup(s.Close)
  return s
 }
 a,b:=makeSource(0x11),makeSource(0x22)
 if a.URL()==b.URL(){t.Fatal("shared source URL")}
 c:=http.Client{Timeout:3*time.Second}
 check:=func(s *Source,mark byte){
  r,e:=c.Get(s.URL());if e!=nil{t.Error(e);return}
  defer r.Body.Close()
  got,e:=io.ReadAll(r.Body)
  want:=[]byte{0,0,0,1,0x67,mark,0,0,0,1,0x68,mark}
  if e!=nil || r.StatusCode!=200 || !bytes.Equal(got,want){t.Errorf("mixed source data: %x %v",got,e)}
 }
 var wg sync.WaitGroup
 wg.Add(2)
 go func(){defer wg.Done();check(a,0x11)}()
 go func(){defer wg.Done();check(b,0x22)}()
 wg.Wait()
 a.Close()
 check(b,0x22)
}
