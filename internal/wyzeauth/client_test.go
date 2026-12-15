package wyzeauth

import (
 "context"
 "encoding/json"
 "io"
 "net/http"
 "strings"
 "testing"
 "time"
)
type roundTripFunc func(*http.Request)(*http.Response,error)
func (f roundTripFunc) RoundTrip(r *http.Request)(*http.Response,error){return f(r)}
func fake(t *testing.T, fn func(*http.Request)string)*Client {
 t.Helper()
 c:=New()
 c.now=func()time.Time{return time.UnixMilli(1234567890)}
 c.http.Transport=roundTripFunc(func(r *http.Request)(*http.Response,error){
  return &http.Response{StatusCode:200,Body:io.NopCloser(strings.NewReader(fn(r))),Header:make(http.Header)},nil
 })
 return c
}
func TestLogin(t *testing.T){
 c:=fake(t,func(r *http.Request)string{
  if r.URL.String()!=loginURL || r.Header.Get("keyid")!="test-id" || r.Header.Get("apikey")!="test-key"{t.Fatal("unexpected request")}
  var b map[string]string
  if json.NewDecoder(r.Body).Decode(&b)!=nil || b["password"]!=md5hex(md5hex(md5hex("synthetic"))) || b["email"]!="test@example.invalid"{t.Fatal("invalid login body")}
  return `{"access_token":"test-access","refresh_token":"test-refresh"}`
 })
 tok,err:=c.Login(context.Background(),Credentials{"test@example.invalid","synthetic","test-id","test-key"})
 if err!=nil || tok.Access!="test-access" || tok.Refresh!="test-refresh"{t.Fatal("login failed")}
}
func TestMFA(t *testing.T){
 c:=fake(t,func(*http.Request)string{return `{"mfa_options":["TotpVerificationCode"]}`})
 _,err:=c.Login(context.Background(),Credentials{"test@example.invalid","synthetic","id","key"})
 if err!=ErrMFA{t.Fatal("MFA must fail closed")}
}
func TestRegister(t *testing.T){
 c:=fake(t,func(r *http.Request)string{
  b,_:=io.ReadAll(r.Body)
  if r.URL.String()!=marsURL+"GW_TEST" || r.Header.Get("signature2")!=signature("test-token",b) || r.Header.Get("access_token")!="test-token"{t.Fatal("invalid Mars request")}
  var payload map[string]any
  if json.Unmarshal(b,&payload)!=nil || payload["nonce"]!="1234567890" || payload["ttl_minutes"]!=float64(10080){t.Fatal("invalid payload")}
  return `{"data":{"accessId":18446744073709551615,"accessToken":"`+strings.Repeat("ab",64)+`"}}`
 })
 out,err:=c.Register(context.Background(),"test-token","GW_TEST")
 if err!=nil || out.AccessID!="18446744073709551615"{t.Fatal("registration failed")}
}
func TestRejectDevice(t *testing.T){
 c:=fake(t,func(*http.Request)string{t.Fatal("unexpected network call");return ""})
 if _,err:=c.Register(context.Background(),"token","GW_../bad");err==nil{t.Fatal("invalid device accepted")}
}
func TestRefresh(t *testing.T){
 c:=fake(t,func(r *http.Request)string{
  if r.URL.String()!=refreshURL{t.Fatal("unexpected URL")}
  return `{"data":{"access_token":"new-access","refresh_token":"new-refresh"}}`
 })
 tok,err:=c.Refresh(context.Background(),"old-refresh")
 if err!=nil || tok.Refresh!="new-refresh"{t.Fatal("refresh failed")}
}
