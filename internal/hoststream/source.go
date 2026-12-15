package hoststream

import(
 "context";"crypto/rand";"encoding/hex";"errors";"io";"net";"net/http";"sync";"time"
 "github.com/Chrisalvir1/Wyze-OG/internal/stream"
)
type Run func(context.Context,io.Writer)error
type Source struct{listener net.Listener;server *http.Server;path string;run Run;gate chan struct{};once sync.Once;cancel context.CancelFunc; shared *sharedProducer}
func New(run Run)(*Source,error){return newSource(run,false,nil)}
func NewShared(run Run,report func(string))(*Source,error){return newSource(run,true,report)}
func newSource(run Run,shared bool,report func(string))(*Source,error){
 if run==nil{return nil,errors.New("missing stream session")}
 l,err:=net.Listen("tcp4","127.0.0.1:0");if err!=nil{return nil,err}
 var b [24]byte
 if _,err=rand.Read(b[:]);err!=nil{l.Close();return nil,err}
 ctx,cancel:=context.WithCancel(context.Background())
 s:=&Source{listener:l,path:"/"+hex.EncodeToString(b[:])+"/video.h264",run:run,gate:make(chan struct{},1),cancel:cancel}
 if shared{s.shared=newSharedProducer(ctx,run,report)}
 s.server=&http.Server{Handler:http.HandlerFunc(s.handle),ReadHeaderTimeout:3*time.Second,IdleTimeout:5*time.Second,MaxHeaderBytes:8192,BaseContext:func(net.Listener)context.Context{return ctx}}
 go func(){_ = s.server.Serve(l);cancel()}()
 return s,nil
}
func(s *Source) URL()string{return "http://"+s.listener.Addr().String()+s.path}
func(s *Source) Close(){s.once.Do(func(){s.cancel();_ = s.server.Close()})}
func(s *Source) handle(w http.ResponseWriter,r *http.Request){
 host,_,err:=net.SplitHostPort(r.Host)
 if err!=nil || host!="127.0.0.1" || r.Header.Get("Origin")!="" || r.Header.Get("Sec-Fetch-Site")=="cross-site"{http.Error(w,"forbidden",403);return}
 if r.URL.Path!=s.path || r.Method!=http.MethodGet{http.NotFound(w,r);return}
 if s.shared!=nil{s.handleShared(w,r);return}
 select{case s.gate<-struct{}{}:defer func(){<-s.gate}();default:http.Error(w,"source busy; retry",503);return}
 w.Header().Set("Content-Type","video/h264");w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff")
 sink:=&responseSink{w:w,ctl:http.NewResponseController(w)}
 err=s.run(r.Context(),stream.NewStartWriter(sink))
 if !sink.started && r.Context().Err()==nil{if err!=nil{http.Error(w,"camera session unavailable",503)}else{http.Error(w,"no camera video",503)}}
}
type responseSink struct{w http.ResponseWriter;ctl *http.ResponseController;started bool}
func(s *responseSink) Write(p []byte)(int,error){
 if err:=s.ctl.SetWriteDeadline(time.Now().Add(3*time.Second));err!=nil{return 0,err}
 s.started=true;n,err:=s.w.Write(p);if err==nil{err=s.ctl.Flush()};return n,err
}
