package main

import (
 "context"
 "errors"
 "fmt"
 "io"
 "os"
 "os/exec"
 "strings"
 "time"

 "github.com/Chrisalvir1/Wyze-OG/internal/localvideo"
)

type diagnosticPlayer struct {
 cmd *exec.Cmd
 done chan struct{}
 err error
}
func playerEnv(env []string)[]string{
 out:=make([]string,0,len(env))
 for _,v:=range env {
  key,_,_:=strings.Cut(v,"=")
  if strings.HasPrefix(strings.ToUpper(key),"WYZE_"){continue}
  out=append(out,v)
 }
 return out
}
func startPlayer(url string)(*diagnosticPlayer,error){
 path,err:=exec.LookPath("ffplay")
 if err!=nil{return nil,errors.New("ffplay not found; required only for this diagnostic")}
 cmd:=exec.Command(path,"-hide_banner","-loglevel","warning","-autoexit","-window_title","Wyze OG - local diagnostic","-f","h264","-i",url)
 cmd.Env=playerEnv(os.Environ())
 cmd.Stdout=os.Stdout
 cmd.Stderr=os.Stderr
 p:=&diagnosticPlayer{cmd:cmd,done:make(chan struct{})}
 if err=cmd.Start();err!=nil{return nil,fmt.Errorf("could not start FFplay: %w",err)}
 go func(){p.err=cmd.Wait();close(p.done)}()
 return p,nil
}
func(p *diagnosticPlayer) Wait(timeout time.Duration)error{
 timer:=time.NewTimer(timeout);defer timer.Stop()
 select{
 case <-p.done:if p.err!=nil{return fmt.Errorf("FFplay exited: %w",p.err)};return nil
 case <-timer.C:return errors.New("FFplay did not finish after source EOF")
 }
}
func(p *diagnosticPlayer) Close(){
 select{case <-p.done:return;default:}
 _=p.cmd.Process.Kill()
 <-p.done
}
func waitReader(e *localvideo.Endpoint,p *diagnosticPlayer)error{
 ctx,cancel:=context.WithTimeout(context.Background(),45*time.Second)
 defer cancel()
 if p==nil{
  if err:=e.Wait(ctx);err!=nil{return fmt.Errorf("HTTP consumer did not connect: %w",err)}
  return nil
 }
 ready:=make(chan error,1)
 go func(){ready<-e.Wait(ctx)}()
 select{
 case err:=<-ready:if err!=nil{return fmt.Errorf("HTTP consumer did not connect: %w",err)};return nil
 case <-p.done:return fmt.Errorf("FFplay exited before connecting (status: %v)",p.err)
 case <-ctx.Done():return errors.New("FFplay did not connect within 45 seconds")
 }
}
func replaySample(path string)error{
 f,err:=os.Open(path)
 if err!=nil{return err}
 defer f.Close()
 info,err:=f.Stat()
 if err!=nil{return err}
 if !info.Mode().IsRegular() || info.Size()<=0 || info.Size()>64<<20{return errors.New("replay requires a nonempty regular H264 sample up to 64 MiB")}
 e,err:=localvideo.New()
 if err!=nil{return err}
 defer e.Close()
 p,err:=startPlayer(e.URL())
 if err!=nil{return err}
 defer p.Close()
 fmt.Println("Offline HTTP replay: no Wyze authentication or camera connection.")
 if err=waitReader(e,p);err!=nil{return err}
 fmt.Println("Local HTTP consumer connected.")
 // Pace a diagnostic sample at approximately its observed transport rate,
 // not an assertion about source timestamps or frame rate.
 buf:=make([]byte,8192)
 for{
  n,readErr:=f.Read(buf)
  if n>0{
   if _,err=e.Write(buf[:n]);err!=nil{return err}
   time.Sleep(40*time.Millisecond)
  }
  if readErr==io.EOF{break}
  if readErr!=nil{return readErr}
 }
 e.Finish()
 if err=p.Wait(20*time.Second);err!=nil{return err}
 fmt.Println("Offline HTTP replay completed.")
 return nil
}
