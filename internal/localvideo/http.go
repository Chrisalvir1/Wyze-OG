// Package localvideo provides a bounded, single-reader H264 diagnostic source.
// It binds only to IPv4 loopback and never starts camera sessions by itself.
package localvideo

import (
 "context"
 "crypto/rand"
 "encoding/hex"
 "errors"
 "io"
 "net"
 "net/http"
 "sync"
 "time"
)

const queueSize=64
const maxChunk=1<<20
var ErrSlowReader=errors.New("local H264 consumer too slow; stream terminated")

type Endpoint struct {
 listener net.Listener
 server *http.Server
 path string
 queue chan []byte
 ready chan struct{}
 done chan struct{}
 mu sync.Mutex
 claimed bool
 finished bool
 closeOnce sync.Once
 stopped chan struct{}
}

func New()(*Endpoint,error){
 l,err:=net.Listen("tcp4","127.0.0.1:0")
 if err!=nil{return nil,err}
 var b [24]byte
 if _,err=rand.Read(b[:]);err!=nil{l.Close();return nil,err}
 e:=&Endpoint{listener:l,path:"/"+hex.EncodeToString(b[:])+"/video.h264",queue:make(chan []byte,queueSize),ready:make(chan struct{}),done:make(chan struct{}),stopped:make(chan struct{})}
 e.server=&http.Server{Handler:http.HandlerFunc(e.handle),ReadHeaderTimeout:3*time.Second,IdleTimeout:5*time.Second,MaxHeaderBytes:8192}
 go func(){_ = e.server.Serve(l);close(e.stopped)}()
 return e,nil
}
func(e *Endpoint) URL()string{return "http://"+e.listener.Addr().String()+e.path}
func(e *Endpoint) Wait(ctx context.Context)error{
 select{case <-e.ready:return nil;case <-e.done:return io.ErrClosedPipe;case <-e.stopped:return errors.New("local HTTP listener stopped before consumer connected");case <-ctx.Done():return ctx.Err()}
}
// Finish ends the byte stream after draining accepted chunks.
func(e *Endpoint) Finish(){
 e.mu.Lock()
 defer e.mu.Unlock()
 if !e.finished{e.finished=true;close(e.queue)}
}
func(e *Endpoint) Close(){
 e.closeOnce.Do(func(){
 e.Finish()
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second)
 defer cancel()
 if e.server.Shutdown(ctx)!=nil{_ = e.server.Close()}
 })
}
func(e *Endpoint) Write(p []byte)(int,error){
 e.mu.Lock()
 defer e.mu.Unlock()
 if e.finished || !e.claimed{return 0,io.ErrClosedPipe}
 select{case <-e.done:return 0,io.ErrClosedPipe;default:}
 if len(p)>maxChunk{return 0,errors.New("H264 chunk exceeds diagnostic limit")}
 if len(p)==0{return 0,nil}
 b:=append([]byte(nil),p...)
 select{
 case e.queue<-b:return len(p),nil
 default:
 e.finished=true
 close(e.queue)
 return 0,ErrSlowReader
 }
}
func(e *Endpoint) handle(w http.ResponseWriter,r *http.Request){
 if r.URL.Path!=e.path || r.Method!=http.MethodGet {http.NotFound(w,r);return}
 // Prevent a browser on a different origin from accessing private video.
 if r.Header.Get("Origin")!="" || r.Header.Get("Sec-Fetch-Site")=="cross-site" {http.Error(w,"forbidden",http.StatusForbidden);return}
 host,_,err:=net.SplitHostPort(r.Host)
 if err!=nil || host!="127.0.0.1"{http.Error(w,"invalid host",http.StatusForbidden);return}
 e.mu.Lock()
 if e.claimed || e.finished{e.mu.Unlock();http.Error(w,"diagnostic consumer already used",http.StatusConflict);return}
 e.claimed=true
 close(e.ready)
 e.mu.Unlock()
 defer close(e.done)
 w.Header().Set("Content-Type","video/h264")
 w.Header().Set("Cache-Control","no-store")
 w.Header().Set("X-Content-Type-Options","nosniff")
 w.WriteHeader(http.StatusOK)
 ctl:=http.NewResponseController(w)
 if ctl.SetWriteDeadline(time.Now().Add(3*time.Second))!=nil{return}
 if ctl.Flush()!=nil{return}
 for {
 select{
 case <-r.Context().Done():return
 case b,ok:=<-e.queue:
 if !ok{return}
 if ctl.SetWriteDeadline(time.Now().Add(3*time.Second))!=nil{return}
 if _,err:=w.Write(b);err!=nil{return}
 if ctl.Flush()!=nil{return}
 }
 }
}
