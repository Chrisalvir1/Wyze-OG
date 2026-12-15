// Command wyze-auth-check checks account authentication without starting video.
package main

import (
 "context"
 "errors"
 "flag"
 "fmt"
 "os"
 "time"

 "github.com/Chrisalvir1/Wyze-OG/internal/wyzeauth"
)

func run() error {
 device:=flag.String("device","","optional exact Wyze GW_ device identifier for Mars registration")
 list:=flag.Bool("list",false,"list account GW_ devices (no media)")
 ip:=flag.String("ip","","match the cloud-reported private IPv4 address (discovery hint only)")
 register:=flag.Bool("register",false,"register the uniquely matched or explicitly selected device with Mars")
 cacheDir:=flag.String("cache","","optional private directory for account tokens and HTTP cooldown")
 flag.Parse()
 if *device!="" && *ip!="" {return errors.New("use either -device or -ip, not both")}
 if *register && *device=="" && *ip=="" {return errors.New("-register requires -device or -ip")}
 c:=wyzeauth.New()
 if *cacheDir!="" {
  cache,err:=wyzeauth.OpenTokenCache(*cacheDir)
  if err!=nil{return err}
  defer cache.Close()
  c.UseCache(cache)
 }
 ctx,cancel:=context.WithTimeout(context.Background(),90*time.Second)
 defer cancel()
 creds:=wyzeauth.Credentials{Email:os.Getenv("WYZE_EMAIL"),Password:os.Getenv("WYZE_PASSWORD"),KeyID:os.Getenv("WYZE_KEY_ID"),APIKey:os.Getenv("WYZE_API_KEY")}
 tokens,err:=c.AccountTokens(ctx,creds)
 if err!=nil{return err}
 fmt.Println("Wyze account tokens OK (not displayed).")
 selected:=*device
 if *list || *ip!="" || *device!="" {
  devices,err:=c.Devices(ctx,tokens.Access)
  if err!=nil{return err}
  fmt.Printf("GW_ devices discovered: %d\n",len(devices))
  if *list || *ip!="" {
   for _,d:=range devices {fmt.Printf("ID=%q name=%q model=%q reported_IP=%q\n",d.ID,d.Name,d.Model,d.IP)}
  }
  if *ip!="" {
   d,err:=wyzeauth.MatchLAN(devices,*ip)
   if err!=nil{return err}
   selected=d.ID
   fmt.Printf("Unique reported-IP match: ID=%q model=%q\n",d.ID,d.Model)
  }
  if *device!=""{
   count:=0
   for _,d:=range devices{if d.ID==*device{count++}}
   if count!=1{return errors.New("explicit device ID not uniquely present in account")}
  }
 }
 if *register || *device!=""{
  if _,err=c.Register(ctx,tokens.Access,selected);err!=nil{return err}
  fmt.Println("Mars registration OK. Gwell credentials received (not displayed).")
 }
 fmt.Println("Authentication check only. No camera stream was opened.")
 return nil
}
func main(){if err:=run();err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}}
