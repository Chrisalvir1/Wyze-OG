package gwellbridge
import ("context";"errors";"testing";"time")
func TestRecoverySerialAndCancel(t *testing.T){
 ctx,cancel:=context.WithTimeout(context.Background(),time.Second);defer cancel()
 calls:=0
 err:=Supervise(ctx,Policy{time.Millisecond,5*time.Millisecond,time.Minute},func(context.Context)(Result,error){
  calls++
  if calls==3{cancel()}
  return Result{},errors.New("disconnected")
 })
 if calls!=3 || !errors.Is(err,context.Canceled){t.Fatal(calls,err)}
}
func TestRecoveryPermanent(t *testing.T){
 stop:=errors.New("invalid credentials")
 calls:=0
 err:=Supervise(context.Background(),DefaultPolicy(),func(context.Context)(Result,error){calls++;return Result{Permanent:true},stop})
 if calls!=1 || !errors.Is(err,stop){t.Fatal(calls,err)}
}
func TestRecoveryServerDelay(t *testing.T){
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Millisecond);defer cancel()
 calls:=0
 err:=Supervise(ctx,Policy{time.Millisecond,2*time.Millisecond,time.Minute},func(context.Context)(Result,error){calls++;return Result{RetryAfter:time.Hour},errors.New("rate limited")})
 if calls!=1 || !errors.Is(err,context.DeadlineExceeded){t.Fatal(calls,err)}
}
