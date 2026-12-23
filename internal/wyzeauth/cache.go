package wyzeauth

import (
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "strconv"
 "strings"
 "time"
)

// TokenCache persists account tokens in a private directory. Windows also encrypts the state using DPAPI.
// Use a dedicated private directory outside the repository.
type cacheState struct {
 Account string
 Tokens Tokens
 Issued time.Time
 BlockedUntil time.Time
}
type TokenCache struct { dir string; state cacheState; lock *os.File }
func OpenTokenCache(dir string)(*TokenCache,error){
 if !filepath.IsAbs(dir){return nil,errors.New("cache directory must be an absolute path outside the repository")}
 if err:=os.Mkdir(dir,0700);err!=nil && !os.IsExist(err){return nil,err}
 st,err:=os.Lstat(dir)
 if err!=nil || !st.IsDir() || !privateCachePath(dir,st){return nil,errors.New("cache directory must be private (0700), not a symlink")}
 // An OS-owned lock is released on process exit, even after power loss.
 // Do not use the new cache concurrently with legacy binaries.
 lock,err:=lockCache(dir)
 if err!=nil{return nil,err}
 c:=&TokenCache{dir:dir,lock:lock}
 if err=c.load();err!=nil{c.Close();return nil,err}
 return c,nil
}
func(c *TokenCache) Close(){if c.lock!=nil{_ = c.lock.Close();c.lock=nil}}
func(c *TokenCache) load()error{
 path:=filepath.Join(c.dir,"state.json")
 st,err:=os.Lstat(path)
 if os.IsNotExist(err){return nil}
 if err!=nil || !st.Mode().IsRegular() || !privateCachePath(path,st){return errors.New("cache state must be a private regular file (0600)")}
 f,err:=os.Open(path)
 if err!=nil{return err}
 defer f.Close()
 b,err:=io.ReadAll(io.LimitReader(f,65537))
 if err==nil && len(b)<=65536 { b,err=decodeCache(b) }
 if err!=nil || len(b)>65536 || json.Unmarshal(b,&c.state)!=nil{return errors.New("invalid token cache; inspect locally without exposing tokens")}
 return nil
}
func(c *TokenCache) save()error{
 data,err:=json.Marshal(c.state)
 if err!=nil{return err}
 data,err=encodeCache(data)
 if err!=nil{return err}
 f,err:=os.CreateTemp(c.dir,".state-")
 if err!=nil{return err}
 defer os.Remove(f.Name())
 if _,err=f.Write(data);err!=nil{f.Close();return err}
 if err=f.Sync();err!=nil{f.Close();return err}
 if err=f.Close();err!=nil{return err}
 return os.Rename(f.Name(),filepath.Join(c.dir,"state.json"))
}
func(c *TokenCache) check(now time.Time)error{
 if now.Before(c.state.BlockedUntil){return fmt.Errorf("Wyze HTTP cooldown active until %s; no request sent",c.state.BlockedUntil.Format(time.RFC3339))}
 return nil
}
func(c *TokenCache) block(until time.Time)error{
 if until.After(c.state.BlockedUntil){c.state.BlockedUntil=until}
 return c.save()
}
func retryDeadline(now time.Time,value string)time.Time{
 // No published fixed Wyze cooldown. One hour is our conservative local
 // default when the server does not provide a usable Retry-After header.
 if n,err:=strconv.ParseInt(strings.TrimSpace(value),10,64);err==nil && n>=0 && n<=9223372036 {
  return now.Add(time.Duration(n)*time.Second)
 }
 if t,err:=http.ParseTime(value);err==nil && t.After(now){return t}
 return now.Add(time.Hour)
}
func accountKey(email string)string{
 s:=sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(email))))
 return hex.EncodeToString(s[:])
}
func(c *Client) UseCache(cache *TokenCache){c.cache=cache}
func(c *Client) AccountTokens(ctx context.Context,creds Credentials)(Tokens,error){
 if c.cache==nil{return c.Login(ctx,creds)}
 cache:=c.cache
 now:=c.now()
 if err:=cache.check(now);err!=nil{return Tokens{},err}
 state:=cache.state
 if state.Account!="" && strings.TrimSpace(creds.Email)!="" && state.Account!=accountKey(creds.Email){return Tokens{},errors.New("cache belongs to a different Wyze account")}
 age:=now.Sub(state.Issued)
 if state.Tokens.Access!="" && age>=0 && age<47*time.Hour{return state.Tokens,nil}
 var tokens Tokens
 var err error
 if state.Tokens.Refresh!="" && age>=0 && age<29*24*time.Hour{
  tokens,err=c.Refresh(ctx,state.Tokens.Refresh)
  // Do not fall back to login on refresh failure or HTTP 429.
 }else{
  tokens,err=c.Login(ctx,creds)
 }
 if err!=nil{return Tokens{},err}
 if strings.TrimSpace(creds.Email)!=""{cache.state.Account=accountKey(creds.Email)}
 cache.state.Tokens=tokens
 cache.state.Issued=c.now()
 if err=cache.save();err!=nil{return Tokens{},fmt.Errorf("could not persist tokens safely: %w",err)}
 return tokens,nil
}
