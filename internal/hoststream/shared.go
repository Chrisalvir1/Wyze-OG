package hoststream

import (
 "context"
 "io"
 "net/http"
 "sync"
 "time"

 "github.com/Chrisalvir1/Wyze-OG/internal/stream"
)

// One upstream per camera, independent of HTTP reader lifetimes.
// Slow readers are disconnected rather than blocking the producer.
type sharedProducer struct {
 ctx context.Context
 run Run
 report func(string)
 mu sync.Mutex
 once sync.Once
 readers map[chan []byte]struct{}
}
func newSharedProducer(ctx context.Context,run Run,report func(string))*sharedProducer{
 return &sharedProducer{ctx:ctx,run:run,report:report,readers:make(map[chan []byte]struct{})}
}
func(p *sharedProducer) subscribe()(chan []byte,bool){
 p.mu.Lock()
 defer p.mu.Unlock()
 if p.ctx.Err()!=nil || len(p.readers)>=8{return nil,false}
 q:=make(chan []byte,128)
 p.readers[q]=struct{}{}
 p.once.Do(func(){go p.loop()})
 return q,true
}
func(p *sharedProducer) remove(q chan []byte){
 p.mu.Lock()
 defer p.mu.Unlock()
 if _,ok:=p.readers[q];ok{delete(p.readers,q);close(q)}
}
func(p *sharedProducer) endReaders(){
 p.mu.Lock()
 defer p.mu.Unlock()
 for q:=range p.readers{delete(p.readers,q);close(q)}
}
func(p *sharedProducer) Write(b []byte)(int,error){
 if err:=p.ctx.Err();err!=nil{return 0,err}
 total:=len(b)
 for len(b)>0{
  n:=len(b);if n>64*1024{n=64*1024}
  chunk:=append([]byte(nil),b[:n]...);b=b[n:]
  p.mu.Lock()
  for q:=range p.readers{
   select{case q<-chunk:default:delete(p.readers,q);close(q)}
  }
  p.mu.Unlock()
 }
 return total,nil
}
func(p *sharedProducer) notify(msg string){if p.report!=nil{p.report(msg)}}
func(p *sharedProducer) loop(){
 defer p.endReaders()
 delay:=time.Second
 for p.ctx.Err()==nil{
  started:=time.Now()
  p.notify("Wyze OG upstream connecting")
  err:=p.run(p.ctx,p)
  // Close the old byte stream; do not splice unrelated encoder sessions.
  p.endReaders()
  if p.ctx.Err()!=nil{return}
  // Do not expose inherited upstream errors that may contain secrets.
  if err!=nil{p.notify("Wyze OG upstream ended with error; reconnecting")}else{p.notify("Wyze OG upstream ended; reconnecting")}
  if time.Since(started)>=time.Minute{delay=time.Second}
  timer:=time.NewTimer(delay)
  select{case <-p.ctx.Done():timer.Stop();return;case <-timer.C:}
  if delay<30*time.Second{delay*=2;if delay>30*time.Second{delay=30*time.Second}}
 }
}
func(s *Source) handleShared(w http.ResponseWriter,r *http.Request){
 q,ok:=s.shared.subscribe()
 if !ok{http.Error(w,"source unavailable",503);return}
 defer s.shared.remove(q)
 w.Header().Set("Content-Type","video/h264")
 w.Header().Set("Cache-Control","no-store")
 w.Header().Set("X-Content-Type-Options","nosniff")
 sink:=&responseSink{w:w,ctl:http.NewResponseController(w)}
 gate:=stream.NewStartWriter(sink)
 timer:=time.NewTimer(60*time.Second)
 defer timer.Stop()
 first:=timer.C
 for{
  select{
   case <-r.Context().Done():return
   case <-first:
    if !sink.started{http.Error(w,"no camera video",503);return}
   case b,ok:=<-q:
    if !ok{
     if !sink.started && r.Context().Err()==nil{http.Error(w,"camera session ended",503)}
     return
    }
    if _,err:=gate.Write(b);err!=nil{
     if !sink.started && r.Context().Err()==nil{http.Error(w,"camera video unavailable",503)}
     return
    }
    if sink.started && first!=nil{timer.Stop();first=nil}
  }
 }
}
var _ io.Writer=(*sharedProducer)(nil)
