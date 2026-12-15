// Command wyze-video-check performs an isolated, bounded LAN media diagnostic.
package main

import (
 "context"
 "errors"
 "flag"
 "fmt"
 "io"
 "log"
 "github.com/Chrisalvir1/Wyze-OG/internal/localvideo"
 "net/netip"
 "os"
 "os/exec"
 "time"

 "github.com/Chrisalvir1/Wyze-OG/internal/gwellbridge"
 "github.com/Chrisalvir1/Wyze-OG/internal/wyzeauth"
)

type counter struct { bytes int64; zeros int; header bool; sps,pps,idr int; output io.Writer; writeErr error }
func (c *counter) Write(p []byte)(int,error){
 if c.writeErr!=nil {return 0,c.writeErr}
 if c.output!=nil {
  n,err:=c.output.Write(p)
  if err==nil && n!=len(p){err=io.ErrShortWrite}
  if err!=nil{c.writeErr=err;return n,err}
 }
 c.bytes+=int64(len(p))
 for _,b:=range p{
  if c.header {
   if b&0x80==0 {switch b&31{case 7:c.sps++;case 8:c.pps++;case 5:c.idr++}}
   c.header=false
   c.zeros=0
   continue
  }
  if b==0 {if c.zeros<3{c.zeros++};continue}
  if b==1 && c.zeros>=2{c.header=true}
  c.zeros=0
 }
 return len(p),nil
}
func run() error {
 device:=flag.String("device","","exact account GW_ identifier")
 ip:=flag.String("ip","","camera private IPv4 address")
 duration:=flag.Duration("duration",20*time.Second,"capture duration after START (5s to 60s)")
 out:=flag.String("out","","optional new private raw H.264 file (never overwritten)")
 cacheDir:=flag.String("cache","","optional private directory for account tokens and HTTP cooldown")
 serve:=flag.Bool("serve",false,"serve one local HTTP H.264 consumer for diagnostic")
 play:=flag.Bool("play",false,"automatically open FFplay for this diagnostic only")
 replay:=flag.String("replay","","offline replay of a previously saved raw H264 sample; no Wyze requests")
 flag.Parse()
 if *replay!="" {
  if !*play || *out!="" || *serve {return errors.New("-replay requires -play and cannot be combined with -out or -serve")}
  return replaySample(*replay)
 }
 if *play {if _,err:=exec.LookPath("ffplay");err!=nil{return errors.New("ffplay not found; install for diagnostics only")}}
 addr,err:=netip.ParseAddr(*ip)
 if err!=nil || !addr.Is4() || !addr.IsPrivate() || *device=="" || *duration<5*time.Second || *duration>60*time.Second{return errors.New("exact device, private IPv4 and duration of 5s to 60s required")}
 // Never print inherited packet dumps or session identifiers.
 log.SetOutput(io.Discard)
 watchdog:=time.AfterFunc(4*time.Minute,func(){fmt.Fprintln(os.Stderr,"Diagnostic deadline reached; any requested output may be partial.");os.Exit(2)})
 defer watchdog.Stop()
 ctx,cancel:=context.WithTimeout(context.Background(),75*time.Second)
 defer cancel()
 c:=wyzeauth.New()
 if *cacheDir!="" {
  cache,err:=wyzeauth.OpenTokenCache(*cacheDir)
  if err!=nil{return err}
  defer cache.Close()
  c.UseCache(cache)
 }
 tokens,err:=c.AccountTokens(ctx,wyzeauth.Credentials{Email:os.Getenv("WYZE_EMAIL"),Password:os.Getenv("WYZE_PASSWORD"),KeyID:os.Getenv("WYZE_KEY_ID"),APIKey:os.Getenv("WYZE_API_KEY")})
 if err!=nil{return err}
 fmt.Println("Wyze account tokens OK")
 ds,err:=c.Devices(ctx,tokens.Access)
 if err!=nil{return err}
 count:=0
 for _,d:=range ds{if d.ID==*device{count++}}
 if count!=1{return errors.New("device not uniquely present in Wyze account")}
 g,err:=c.Register(ctx,tokens.Access,*device)
 if err!=nil{return err}
 fmt.Println("Mars registration OK")
 sink:=&counter{}
 var endpoint *localvideo.Endpoint
 var player *diagnosticPlayer
 if *serve || *play {
  endpoint,err=localvideo.New()
  if err!=nil{return err}
  defer endpoint.Close()
  if *play {
   player,err=startPlayer(endpoint.URL())
   if err!=nil{return err}
   defer player.Close()
   fmt.Println("FFplay started automatically; waiting for local HTTP connection.")
  }else{
   fmt.Printf("Local H.264 URL (private): %s\n",endpoint.URL())
   fmt.Println("Open this URL in a local consumer within 45 seconds.")
  }
  if err=waitReader(endpoint,player);err!=nil{return err}
  fmt.Println("Local HTTP consumer connected.")
  sink.output=endpoint
 }
 var file *os.File
 if *out!="" {
  file,err=os.OpenFile(*out,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600)
  if err!=nil{return fmt.Errorf("cannot create new private sample: %w",err)}
  defer file.Close()
  if sink.output!=nil {sink.output=io.MultiWriter(file,sink.output)} else {sink.output=file}
 }
 sess,err:=gwellbridge.New(gwellbridge.Config{DeviceID:*device,LANIP:*ip,AccessID:g.AccessID,AccessToken:g.AccessToken,StreamDuration:*duration},sink)
 if err!=nil{return err}
 fmt.Println("Negotiating local video; cloud signaling may be used, relay media disabled.")
 err=sess.Run(*device)
 if endpoint!=nil {endpoint.Finish()}
 fmt.Printf("Media bytes=%d AnnexB candidates SPS=%d PPS=%d IDR=%d\n",sink.bytes,sink.sps,sink.pps,sink.idr)
 if file!=nil {
  closeErr:=file.Close()
  if sink.writeErr!=nil{return fmt.Errorf("sample write failed; output may be incomplete: %w",sink.writeErr)}
  if closeErr!=nil{return fmt.Errorf("sample close failed: %w",closeErr)}
 }
 if sink.writeErr!=nil{return fmt.Errorf("diagnostic output failed: %w",sink.writeErr)}
 if err!=nil{return err}
 if sink.bytes==0 || sink.sps==0 || sink.pps==0 || sink.idr==0{return errors.New("no complete H.264 parameter-set/keyframe evidence")}
 if player!=nil {if err=player.Wait(15*time.Second);err!=nil{return err}}
 fmt.Println("H.264 Annex-B candidate data received; decode and packet capture still required.")
 if file!=nil {fmt.Println("Private raw H.264 sample saved; no transcoding performed.")} else {fmt.Println("No video saved.")}
 return nil
}
func main(){if err:=run();err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}}
