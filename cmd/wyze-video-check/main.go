// Command wyze-video-check performs an isolated, bounded LAN media diagnostic.
package main

import (
 "context"
 "errors"
 "flag"
 "fmt"
 "io"
 "log"
 "net/netip"
 "os"
 "time"

 "github.com/Chrisalvir1/Wyze-OG/internal/gwellbridge"
 "github.com/Chrisalvir1/Wyze-OG/internal/wyzeauth"
)

type counter struct { bytes int64; zeros int; header bool; sps,pps,idr int }
func (c *counter) Write(p []byte)(int,error){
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
 flag.Parse()
 addr,err:=netip.ParseAddr(*ip)
 if err!=nil || !addr.Is4() || !addr.IsPrivate() || *device=="" || *duration<5*time.Second || *duration>60*time.Second{return errors.New("exact device, private IPv4 and duration of 5s to 60s required")}
 // Never print inherited packet dumps or session identifiers.
 log.SetOutput(io.Discard)
 watchdog:=time.AfterFunc(4*time.Minute,func(){fmt.Fprintln(os.Stderr,"Diagnostic deadline reached; no video was saved.");os.Exit(2)})
 defer watchdog.Stop()
 ctx,cancel:=context.WithTimeout(context.Background(),75*time.Second)
 defer cancel()
 c:=wyzeauth.New()
 tokens,err:=c.Login(ctx,wyzeauth.Credentials{Email:os.Getenv("WYZE_EMAIL"),Password:os.Getenv("WYZE_PASSWORD"),KeyID:os.Getenv("WYZE_KEY_ID"),APIKey:os.Getenv("WYZE_API_KEY")})
 if err!=nil{return err}
 fmt.Println("Wyze login OK")
 ds,err:=c.Devices(ctx,tokens.Access)
 if err!=nil{return err}
 count:=0
 for _,d:=range ds{if d.ID==*device{count++}}
 if count!=1{return errors.New("device not uniquely present in Wyze account")}
 g,err:=c.Register(ctx,tokens.Access,*device)
 if err!=nil{return err}
 fmt.Println("Mars registration OK")
 sink:=&counter{}
 sess,err:=gwellbridge.New(gwellbridge.Config{DeviceID:*device,LANIP:*ip,AccessID:g.AccessID,AccessToken:g.AccessToken,StreamDuration:*duration},sink)
 if err!=nil{return err}
 fmt.Println("Negotiating local video; cloud signaling may be used, relay media disabled.")
 err=sess.Run(*device)
 fmt.Printf("Media bytes=%d AnnexB candidates SPS=%d PPS=%d IDR=%d\n",sink.bytes,sink.sps,sink.pps,sink.idr)
 if err!=nil{return err}
 if sink.bytes==0 || sink.sps==0 || sink.pps==0 || sink.idr==0{return errors.New("no complete H.264 parameter-set/keyframe evidence")}
 fmt.Println("H.264 Annex-B candidate data received; decode and packet capture still required. No video saved.")
 return nil
}
func main(){if err:=run();err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}}
