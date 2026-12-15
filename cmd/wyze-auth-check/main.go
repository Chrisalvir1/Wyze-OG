// Command wyze-auth-check checks account authentication without starting video.
package main

import (
 "context"
 "flag"
 "fmt"
 "os"
 "time"

 "github.com/Chrisalvir1/Wyze-OG/internal/wyzeauth"
)
func run() error {
 device:=flag.String("device","","optional exact Wyze GW_ device identifier for Mars registration")
 flag.Parse()
 c:=wyzeauth.New()
 ctx,cancel:=context.WithTimeout(context.Background(),45*time.Second)
 defer cancel()
 creds:=wyzeauth.Credentials{Email:os.Getenv("WYZE_EMAIL"),Password:os.Getenv("WYZE_PASSWORD"),KeyID:os.Getenv("WYZE_KEY_ID"),APIKey:os.Getenv("WYZE_API_KEY")}
 tokens,err:=c.Login(ctx,creds)
 if err!=nil{return err}
 fmt.Println("Wyze account login OK. Tokens received (not displayed).")
 if *device!=""{
  if _,err=c.Register(ctx,tokens.Access,*device);err!=nil{return err}
  fmt.Println("Mars registration OK. Gwell credentials received (not displayed).")
 }
 fmt.Println("Authentication check only. No camera stream was opened.")
 return nil
}
func main(){if err:=run();err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}}
