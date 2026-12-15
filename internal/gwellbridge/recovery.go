package gwellbridge

import ("context";"errors";"io";"time")

type Attempt func(context.Context) (Result,error)
type Result struct {HealthyFor time.Duration; Permanent bool; RetryAfter time.Duration}
type Policy struct {Initial time.Duration; Maximum time.Duration; ResetAfter time.Duration}
func DefaultPolicy()Policy{return Policy{2*time.Second,time.Minute,time.Minute}}

// Supervise runs one attempt at a time. The caller supplies credentials,
// retry classification and a fresh sink; no HTTP login occurs here.
func Supervise(ctx context.Context,p Policy,attempt Attempt)error{
 if attempt==nil || p.Initial<=0 || p.Maximum<p.Initial || p.ResetAfter<=0{return errors.New("invalid recovery policy")}
 delay:=p.Initial
 for{
  if err:=ctx.Err();err!=nil{return err}
  result,err:=attempt(ctx)
  if ctx.Err()!=nil{return ctx.Err()}
  if result.Permanent{
   if err==nil{return errors.New("permanent camera session failure")}
   return err
  }
  if result.HealthyFor>=p.ResetAfter{delay=p.Initial}
  wait:=delay
  if result.RetryAfter>wait{wait=result.RetryAfter}
  timer:=time.NewTimer(wait)
  select{case <-ctx.Done():timer.Stop();return ctx.Err();case <-timer.C:}
  if delay>=p.Maximum-delay{delay=p.Maximum}else{delay*=2}
 }
}
func RunAttempt(ctx context.Context,c Config,sink io.Writer)error{
 if c.MediaIdleTimeout<=0{c.MediaIdleTimeout=15*time.Second}
 session,err:=New(c,sink)
 if err!=nil{return err}
 return session.RunContext(ctx,c.DeviceID)
}
