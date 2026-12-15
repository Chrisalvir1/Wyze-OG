// Package wyzeauth implements account login and experimental Mars registration.
package wyzeauth

import (
 "bytes"
 "context"
 "crypto/hmac"
 "crypto/md5"
 "crypto/rand"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net/http"
 "regexp"
 "strconv"
 "strings"
 "time"
)

const loginURL = "https://auth-prod.api.wyze.com/api/user/login"
const refreshURL = "https://api.wyzecam.com/app/user/refresh_token"
const marsURL = "https://wyze-mars-service.wyzecam.com/plugin/mars/v2/regist_gw_user/"
const appID = "9319141212m2ik"
// Public protocol signing constant documented by the wyze-sdk implementation.
// Not an account credential; MD5 is used solely for legacy wire compatibility.
const marsSalt = "wyze_app_secret_key_132"

var ErrMFA = errors.New("Wyze requires additional verification; interactive MFA is not implemented")
var devicePattern = regexp.MustCompile(`^GW_[A-Za-z0-9_-]{1,128}$`)

type Credentials struct { Email, Password, KeyID, APIKey string }
type Tokens struct {
 Access string `json:"access_token"`
 Refresh string `json:"refresh_token"`
}
type GwellCredentials struct {
 AccessID string
 AccessToken string
}
type Client struct { http *http.Client; now func() time.Time; cache *TokenCache }

func New() *Client {
 return &Client{http: &http.Client{Timeout: 20*time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, now: time.Now}
}
func md5hex(s string) string { sum:=md5.Sum([]byte(s)); return hex.EncodeToString(sum[:]) }
func signature(token string, body []byte) string {
 mac:=hmac.New(md5.New, []byte(md5hex(token+marsSalt)))
 mac.Write(body)
 return hex.EncodeToString(mac.Sum(nil))
}
func (c *Client) post(ctx context.Context, endpoint string, body []byte, headers map[string]string, dst any) error {
 if c.cache!=nil {if err:=c.cache.check(c.now());err!=nil{return err}}
 req, err := http.NewRequestWithContext(ctx,http.MethodPost,endpoint,bytes.NewReader(body))
 if err!=nil { return errors.New("could not construct Wyze request") }
 req.Header.Set("Content-Type","application/json")
 for k,v:=range headers { req.Header.Set(k,v) }
 resp,err:=c.http.Do(req)
 if err!=nil { return errors.New("Wyze request failed (network or timeout)") }
 defer resp.Body.Close()
 phase:="Mars registration"
 switch endpoint {case loginURL:phase="account login";case refreshURL:phase="token refresh";case devicesURL:phase="device discovery"}
 if resp.StatusCode==http.StatusTooManyRequests {
  until:=retryDeadline(c.now(),resp.Header.Get("Retry-After"))
  if c.cache!=nil {if err:=c.cache.block(until);err!=nil{return fmt.Errorf("Wyze %s HTTP 429; could not save cooldown: %w",phase,err)}}
  return fmt.Errorf("Wyze %s HTTP 429; no automatic retry; do not retry before %s (local minimum if header absent)",phase,until.Format(time.RFC3339))
 }
 if resp.StatusCode!=200 { return fmt.Errorf("Wyze %s HTTP status %d",phase,resp.StatusCode) }
 data,err:=io.ReadAll(io.LimitReader(resp.Body,1048577))
 if err!=nil || len(data)>1048576 { return errors.New("invalid or oversized Wyze response") }
 if json.Unmarshal(data,dst)!=nil { return errors.New("invalid Wyze JSON response") }
 return nil
}
func (c *Client) Login(ctx context.Context, creds Credentials) (Tokens,error) {
 if strings.TrimSpace(creds.Email)=="" || creds.Password=="" || strings.TrimSpace(creds.KeyID)=="" || strings.TrimSpace(creds.APIKey)=="" { return Tokens{},errors.New("all four Wyze credentials are required") }
 body,err:=json.Marshal(struct {Email string `json:"email"`; Password string `json:"password"`}{creds.Email,md5hex(md5hex(md5hex(creds.Password)))})
 if err!=nil{return Tokens{},err}
 var result struct { Tokens; MFA json.RawMessage `json:"mfa_options"` }
 if err=c.post(ctx,loginURL,body,map[string]string{"keyid":creds.KeyID,"apikey":creds.APIKey},&result);err!=nil{return Tokens{},err}
 if result.Access=="" {
  if len(result.MFA)>0 && string(result.MFA)!="null" && string(result.MFA)!="[]" { return Tokens{},ErrMFA }
  return Tokens{},errors.New("Wyze did not return an access token")
 }
 return result.Tokens,nil
}
func (c *Client) Refresh(ctx context.Context, refresh string) (Tokens,error) {
 if refresh=="" {return Tokens{},errors.New("refresh token required")}
 body,err:=json.Marshal(map[string]any{"app_ver":"wyze_developer_api","app_version":"wyze_developer_api","phone_id":"wyze_developer_api","refresh_token":refresh,"sc":"wyze_developer_api","sv":"wyze_developer_api","ts":c.now().UnixMilli()})
 if err!=nil{return Tokens{},err}
 var result struct { Data Tokens `json:"data"` }
 if err=c.post(ctx,refreshURL,body,nil,&result);err!=nil{return Tokens{},err}
 if result.Data.Access=="" || result.Data.Refresh=="" {return Tokens{},errors.New("Wyze did not return refreshed tokens")}
 return result.Data,nil
}
func randomID() (string,error) {
 var b [16]byte
 if _,err:=rand.Read(b[:]);err!=nil{return "",err}
 b[6]=b[6]&15|64; b[8]=b[8]&63|128
 s:=hex.EncodeToString(b[:])
 return s[:8]+"-"+s[8:12]+"-"+s[12:16]+"-"+s[16:20]+"-"+s[20:],nil
}
// Register is experimental: Mars is not part of the documented developer login API.
func (c *Client) Register(ctx context.Context, access, deviceID string) (GwellCredentials,error) {
 if access=="" || !devicePattern.MatchString(deviceID) {return GwellCredentials{},errors.New("account token and exact GW_ device ID required")}
 id,err:=randomID();if err!=nil{return GwellCredentials{},err}
 nonce:=strconv.FormatInt(c.now().UnixMilli(),10)
 body,err:=json.Marshal(struct {TTL int `json:"ttl_minutes"`; Nonce string `json:"nonce"`; ID string `json:"unique_id"`}{10080,nonce,id})
 if err!=nil{return GwellCredentials{},err}
 var result struct { Data struct { ID json.RawMessage `json:"accessId"`; Token string `json:"accessToken"` } `json:"data"`; ID json.RawMessage `json:"accessId"`; Token string `json:"accessToken"` }
 headers:=map[string]string{"appid":appID,"access_token":access,"requestid":md5hex(md5hex(nonce)),"signature2":signature(access,body)}
 if err=c.post(ctx,marsURL+deviceID,body,headers,&result);err!=nil{return GwellCredentials{},err}
 raw,token:=result.Data.ID,result.Data.Token
 if token=="" {raw,token=result.ID,result.Token}
 var accessID string
 if json.Unmarshal(raw,&accessID)!=nil { accessID=string(raw) }
 if _,err=strconv.ParseUint(accessID,10,64);err!=nil {if _,err=strconv.ParseInt(accessID,10,64);err!=nil{return GwellCredentials{},errors.New("invalid Mars access ID")}}
 if len(token)<128 {return GwellCredentials{},errors.New("missing or invalid Mars access token")}
 if _,err=hex.DecodeString(token[:128]);err!=nil{return GwellCredentials{},errors.New("invalid Mars token encoding")}
 return GwellCredentials{accessID,token},nil
}
