package entities

import (
 "context"
 "errors"
 "testing"
)

type backendFunc func(context.Context,bool)(bool,error)
func(f backendFunc) SetAndRead(ctx context.Context,on bool)(bool,error){return f(ctx,on)}

func TestSpotlightConfirmation(t *testing.T){
 fail:=false
 b:=backendFunc(func(_ context.Context,on bool)(bool,error){
 if fail{return false,errors.New("offline")}
 return on,nil
 })
 s,err:=NewSpotlight("GW_TEST",b)
 if err!=nil{t.Fatal(err)}
 if err=s.SetOn();err!=nil || !s.IsOn(){t.Fatal("confirmed ON not reflected")}
 fail=true
 if err=s.SetOff();err==nil || !s.IsOn(){t.Fatal("unconfirmed state changed")}
 if err=s.SetBrightness(20);!errors.Is(err,ErrUnsupported){t.Fatal("unsupported capability accepted")}
}
func TestSirenObservedState(t *testing.T){
 s,err:=NewSiren("GW_TEST",backendFunc(func(context.Context,bool)(bool,error){return false,nil}))
 if err!=nil{t.Fatal(err)}
 if err=s.SetActive();!errors.Is(err,ErrUnconfirmed) || s.IsActive(){t.Fatal("false success")}
 if err=s.SetVolume(50);!errors.Is(err,ErrUnsupported){t.Fatal("unsupported volume accepted")}
}
