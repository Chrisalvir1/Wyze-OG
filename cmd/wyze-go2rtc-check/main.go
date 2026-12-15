// Command wyze-go2rtc-check verifies an isolated go2rtc HTTP-to-RTSP path
// using an existing raw H264 sample, without Wyze login or camera access.
package main

import (
 "bytes"
 "context"
 "crypto/rand"
 "encoding/hex"
 "encoding/json"
 "errors"
 "flag"
 "fmt"
 "io"
 "net"
 "os"
 "os/exec"
 "path/filepath"
 "strconv"
 "strings"
 "time"

 "github.com/Chrisalvir1/Wyze-OG/internal/localvideo"
 "github.com/Chrisalvir1/Wyze-OG/internal/stream"
)

const targetFrames=80

func config(source, name, addr string) ([]byte,error) {
 return json.Marshal(map[string]any{
  "app":map[string]any{"modules":[]string{"api","http","rtsp","mpeg"}},
  "api":map[string]any{"listen":""},
  "rtsp":map[string]any{"listen":addr},
  "webrtc":map[string]any{"listen":"","ice_servers":[]string{}},
  "streams":map[string]any{name:source},
  "log":map[string]any{"level":"warn"},
 })
}
func childEnv()[]string{
 var env []string
 for _,v:=range os.Environ(){
  k,_,_:=strings.Cut(v,"=")
  if !strings.HasPrefix(strings.ToUpper(k),"WYZE_"){env=append(env,v)}
 }
 return env
}
func executable(name string)(string,error){
 p,err:=exec.LookPath(name)
 if err!=nil{return "",err}
 return filepath.Abs(p)
}
func freeAddr()(string,error){
 l,err:=net.Listen("tcp4","127.0.0.1:0")
 if err!=nil{return "",err}
 addr:=l.Addr().String()
 return addr,l.Close()
}
func waitPort(ctx context.Context,addr string,done <-chan struct{})error{
 timer:=time.NewTicker(100*time.Millisecond)
 defer timer.Stop()
 for{
  select{
  case <-ctx.Done():return errors.New("isolated go2rtc did not open RTSP listener")
  case <-done:return errors.New("isolated go2rtc exited before opening RTSP listener")
  case <-timer.C:
   c,err:=net.DialTimeout("tcp4",addr,100*time.Millisecond)
   if err==nil{c.Close();return nil}
  }
 }
}
func frames(progress string)int{
 max:=0
 for _,line:=range strings.Split(progress,"\n"){
  if v,ok:=strings.CutPrefix(line,"frame=");ok{
   n,err:=strconv.Atoi(strings.TrimSpace(v))
   if err==nil && n>max{max=n}
  }
 }
 return max
}
func run()error{
 sample:=flag.String("sample","","existing raw H264 diagnostic file")
 binary:=flag.String("go2rtc","go2rtc","path to trusted go2rtc executable")
 flag.Parse()
 if *sample==""{return errors.New("-sample is required")}
 go2rtc,err:=executable(*binary)
 if err!=nil{return errors.New("go2rtc executable not found; supply -go2rtc /absolute/path")}
 ffmpeg,err:=executable("ffmpeg")
 if err!=nil{return errors.New("ffmpeg is required for this diagnostic only")}
 f,err:=os.Open(*sample)
 if err!=nil{return err}
 defer f.Close()
 st,err:=f.Stat()
 if err!=nil{return err}
 if !st.Mode().IsRegular() || st.Size()<4 || st.Size()>64<<20{return errors.New("sample must be a regular H264 file up to 64 MiB")}
 raw,err:=io.ReadAll(io.LimitReader(f,(64<<20)+1))
 if err!=nil{return err}
 if len(raw)<4 || len(raw)>64<<20{return errors.New("invalid sample size")}
 fmt.Printf("Original sample prefix: %x\n",raw[:4])
 normalized,stats,err:=stream.PrepareAnnexB(raw)
 if err!=nil{return err}
 fmt.Printf("Prepared prefix: %x; discarded leading bytes=%d; expanded start codes=%d; SPS=%d PPS=%d IDR=%d\n",normalized[:4],stats.LeadingBytes,stats.Expanded,stats.SPS,stats.PPS,stats.IDR)
 fmt.Println("Sample normalization only; internal vendor framing is not yet verified.")
 reader:=bytes.NewReader(normalized)
 e,err:=localvideo.New()
 if err!=nil{return err}
 defer e.Close()
 addr,err:=freeAddr()
 if err!=nil{return err}
 var nonce [12]byte
 if _,err=rand.Read(nonce[:]);err!=nil{return err}
 name:="wyze_diag_"+hex.EncodeToString(nonce[:])
 dir,err:=os.MkdirTemp("","wyze-go2rtc-check-")
 if err!=nil{return err}
 defer os.RemoveAll(dir)
 cfg,err:=config(e.URL(),name,addr)
 if err!=nil{return err}
 cfgPath:=filepath.Join(dir,"go2rtc.yaml")
 if err=os.WriteFile(cfgPath,cfg,0600);err!=nil{return err}
 ctx,cancel:=context.WithTimeout(context.Background(),90*time.Second)
 defer cancel()
 child:=exec.CommandContext(ctx,go2rtc,"-config",cfgPath)
 child.Dir=dir
 child.Env=childEnv()
 child.Stdout=os.Stderr
 child.Stderr=os.Stderr
 if err=child.Start();err!=nil{return err}
 stopped:=make(chan struct{})
 go func(){_ = child.Wait();close(stopped)}()
 defer func(){_ = child.Process.Kill();<-stopped}()
 startCtx,stopStart:=context.WithTimeout(ctx,10*time.Second)
 err=waitPort(startCtx,addr,stopped)
 stopStart()
 if err!=nil{return err}
 fmt.Println("Isolated RTSP listener ready; production configuration untouched.")
 // The random stream name prevents a port race from accidentally testing
 // an unrelated pre-existing server. Only the private HTTP source is defined.
 url:="rtsp://"+addr+"/"+name
 probe:=exec.CommandContext(ctx,ffmpeg,"-nostdin","-v","error","-xerror","-rtsp_transport","tcp","-i",url,"-map","0:v:0","-an","-frames:v",strconv.Itoa(targetFrames),"-progress","pipe:1","-nostats","-f","null","-")
 probe.Env=childEnv()
 probe.Dir=dir
 probe.Stderr=os.Stderr
 output:=make(chan struct{data []byte;err error},1)
 go func(){b,err:=probe.Output();output<-struct{data []byte;err error}{b,err}}()
 ready:=make(chan error,1)
 go func(){ready<-e.Wait(ctx)}()
 select{
 case err=<-ready:if err!=nil{return err}
 case p:=<-output:return fmt.Errorf("RTSP decoder exited before HTTP connection: %v",p.err)
 case <-stopped:return errors.New("go2rtc exited before HTTP connection")
 case <-ctx.Done():return ctx.Err()
 }
 fmt.Println("go2rtc connected to native HTTP source.")
 buf:=make([]byte,8192)
 tick:=time.NewTicker(40*time.Millisecond)
 defer tick.Stop()
 for{
  select{
  case p:=<-output:
   if p.err!=nil{return fmt.Errorf("RTSP decode failed: %w",p.err)}
   n:=frames(string(p.data))
   if n<targetFrames{return fmt.Errorf("only %d decoded RTSP frames",n)}
   fmt.Printf("PASS: %d frames decoded through HTTP -> go2rtc -> RTSP; no transcoding or Wyze requests.\n",n)
   return nil
  case <-ctx.Done():return ctx.Err()
  case <-stopped:return errors.New("go2rtc exited during playback")
  case <-tick.C:
   n,re:=reader.Read(buf)
   if n>0 {
    if _,err=e.Write(buf[:n]);err!=nil {
     // The decoder may already have reached its frame goal and disconnected.
     e.Finish()
     select{
     case p:=<-output:
      if p.err==nil && frames(string(p.data))>=targetFrames{fmt.Printf("PASS: %d frames decoded through HTTP -> go2rtc -> RTSP.\n",frames(string(p.data)));return nil}
      return fmt.Errorf("source stopped before successful decode: %v",p.err)
     case <-ctx.Done():return ctx.Err()
     case <-time.After(5*time.Second):return err
     }
    }
   }
   if re==io.EOF{
    e.Finish()
    tick.Stop()
   }else if re!=nil{return re}
  }
 }
}
func main(){if err:=run();err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}}
