package wyzeauth

import (
 "context"
 "bytes"
 "runtime"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"
)
func TestPersistentTokens(t *testing.T){
 dir:=filepath.Join(t.TempDir(),"tokens")
 cache,err:=OpenTokenCache(dir);if err!=nil{t.Fatal(err)}
 c:=fake(t,func(*http.Request)string{return `{"access_token":"test-access","refresh_token":"test-refresh"}`})
 c.UseCache(cache)
 creds:=Credentials{"test@example.invalid","synthetic","id","key"}
 if _,err=c.AccountTokens(context.Background(),creds);err!=nil{t.Fatal(err)}
 cache.Close()
 cache,err=OpenTokenCache(dir);if err!=nil{t.Fatal(err)};defer cache.Close()
 c=fake(t,func(*http.Request)string{t.Fatal("unexpected login");return ""});c.UseCache(cache)
 got,err:=c.AccountTokens(context.Background(),Credentials{})
 if err!=nil || got.Access!="test-access"{t.Fatal("cache not reused")}
 st,err:=os.Stat(filepath.Join(dir,"state.json"))
 if err!=nil || (runtime.GOOS!="windows" && st.Mode().Perm()!=0600){t.Fatal("unsafe cache permissions")}
 if runtime.GOOS=="windows" {
  data,err:=os.ReadFile(filepath.Join(dir,"state.json"))
  if err!=nil || bytes.Contains(data,[]byte("test-access")){t.Fatal("Windows cache exposed plaintext credentials")}
 }
 if _,err=c.AccountTokens(context.Background(),Credentials{Email:"other@example.invalid"});err==nil{t.Fatal("account mismatch accepted")}
}
func TestPersistent429(t *testing.T){
 dir:=filepath.Join(t.TempDir(),"tokens")
 cache,err:=OpenTokenCache(dir);if err!=nil{t.Fatal(err)}
 c:=New();c.now=func()time.Time{return time.Unix(1234567890,0)}
 calls:=0
 c.http.Transport=roundTripFunc(func(*http.Request)(*http.Response,error){
 calls++
 return &http.Response{StatusCode:429,Header:http.Header{"Retry-After":[]string{"120"}},Body:io.NopCloser(strings.NewReader(""))},nil
 })
 c.UseCache(cache)
 creds:=Credentials{"test@example.invalid","synthetic","id","key"}
 if _,err=c.AccountTokens(context.Background(),creds);err==nil{t.Fatal("429 accepted")}
 cache.Close()
 cache,err=OpenTokenCache(dir);if err!=nil{t.Fatal(err)};defer cache.Close()
 c.UseCache(cache)
 if _,err=c.AccountTokens(context.Background(),creds);err==nil || calls!=1{t.Fatal("cooldown not respected")}
}
func TestRefreshCached(t *testing.T){
 cache,err:=OpenTokenCache(filepath.Join(t.TempDir(),"tokens"));if err!=nil{t.Fatal(err)};defer cache.Close()
 c:=fake(t,func(r *http.Request)string{if r.URL.String()!=refreshURL{t.Fatal("unexpected login")};return `{"data":{"access_token":"new","refresh_token":"next"}}`})
 cache.state=cacheState{Tokens:Tokens{"old","refresh"},Issued:c.now().Add(-48*time.Hour)}
 c.UseCache(cache)
 got,err:=c.AccountTokens(context.Background(),Credentials{})
 if err!=nil || got.Access!="new"{t.Fatal("refresh failed")}
}
