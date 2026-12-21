package main

import(
 "context";"encoding/json";"errors";"net/netip";"os";"path/filepath";"strings";"time"
 cui "github.com/cameraui/sdk/go"
 "github.com/Chrisalvir1/Wyze-OG/internal/wyzeauth"
)

var _ cui.DiscoveryProvider=(*plugin)(nil)
var _ cui.StorageSchemaProvider=(*plugin)(nil)
func(p *plugin) StorageSchema()[]cui.JsonSchema{
 store:=true
 return []cui.JsonSchema{
  {Type:cui.JsonSchemaTypeString,Key:"email",Title:"Wyze account email",Store:&store},
  {Type:cui.JsonSchemaTypeString,Key:"password",Title:"Wyze password",Format:cui.StringFormatPassword,Store:&store},
  {Type:cui.JsonSchemaTypeString,Key:"keyId",Title:"Wyze API Key ID",Format:cui.StringFormatPassword,Store:&store},
  {Type:cui.JsonSchemaTypeString,Key:"apiKey",Title:"Wyze API Key",Format:cui.StringFormatPassword,Store:&store},
  {Type:cui.JsonSchemaTypeString,Key:"speakerCamera",Title:"Speaker camera native ID",Store:&store},
  {Type:cui.JsonSchemaTypeString,Key:"speakerBind",Title:"Speaker TLS bind address and port",Store:&store},
  {Type:cui.JsonSchemaTypeString,Key:"speakerToken",Title:"Speaker bearer token",Format:cui.StringFormatPassword,Store:&store},
  {Type:cui.JsonSchemaTypeString,Key:"speakerCert",Title:"Speaker TLS certificate path",Store:&store},
  {Type:cui.JsonSchemaTypeString,Key:"speakerKey",Title:"Speaker TLS private key path",Store:&store},
  {Type:cui.JsonSchemaTypeString,Key:"cameraAddresses",Title:"Camera LAN addresses (JSON)",Description:"Filled on adoption. Restart plugin after address changes. Use DHCP reservations.",DefaultValue:"{}",Store:&store},
 }
}
func(p *plugin) value(key string)string{v,_:=p.Storage.GetValue(key,"").(string);return v}
func validIP(ip string)bool{a,e:=netip.ParseAddr(ip);return e==nil&&a.Is4()&&a.IsPrivate()}
func og(d wyzeauth.Device)bool{return d.Model=="GW_GC1" && strings.HasPrefix(d.ID,"GW_GC1_")}
func(p *plugin) addresses()(map[string]string,error){
 m:=map[string]string{}
 raw:=p.value("cameraAddresses")
 if raw!="" && (json.Unmarshal([]byte(raw),&m)!=nil || m==nil){return nil,errors.New("invalid camera LAN address settings")}
 return m,nil
}
func(p *plugin) withAccount(ctx context.Context,fn func(*wyzeauth.Client,wyzeauth.Tokens)error)error{
 p.accountMu.Lock();defer p.accountMu.Unlock()
 if err:=ctx.Err();err!=nil{return err}
 home,err:=os.UserHomeDir();if err!=nil{return errors.New("cannot locate Wyze cache")}
 cache,err:=wyzeauth.OpenTokenCache(filepath.Join(home,".wyze-og-cameraui"));if err!=nil{return err};defer cache.Close()
 c:=wyzeauth.New();c.UseCache(cache)
 t,err:=c.AccountTokens(ctx,wyzeauth.Credentials{Email:p.value("email"),Password:p.value("password"),KeyID:p.value("keyId"),APIKey:p.value("apiKey")})
 if err!=nil{return err}
 return fn(c,t)
}
func(p *plugin) discover()([]wyzeauth.Device,error){
 p.mu.Lock()
 if time.Since(p.deviceAt)<5*time.Minute{ds:=append([]wyzeauth.Device(nil),p.devices...);p.mu.Unlock();return ds,nil}
 if time.Now().Before(p.deviceRetry){p.mu.Unlock();return nil,errors.New("device discovery cooling down")}
 p.deviceRetry=time.Now().Add(time.Minute);p.mu.Unlock()
 ctx,cancel:=context.WithTimeout(context.Background(),45*time.Second);defer cancel()
 var ds []wyzeauth.Device
 err:=p.withAccount(ctx,func(c *wyzeauth.Client,t wyzeauth.Tokens)error{var e error;ds,e=c.Devices(ctx,t.Access);return e})
 if err!=nil{return nil,err}
 p.mu.Lock();p.devices=ds;p.deviceAt=time.Now();p.mu.Unlock()
 return ds,nil
}
func(p *plugin) OnDiscoverCameras()([]cui.DiscoveredCamera,error){
 ds,err:=p.discover();if err!=nil{return nil,err}
 p.mu.Lock();defer p.mu.Unlock()
 adopted:=map[string]bool{}
 for _,c:=range p.cameras{adopted[c.NativeID()]=true}
 return availableOG(ds,adopted),nil
}
func(p *plugin) OnGetCameraSettings(_ cui.DiscoveredCamera)([]cui.JsonSchema,error){
 return []cui.JsonSchema{{Type:cui.JsonSchemaTypeString,Key:"lanIP",Title:"Camera private IPv4 address",Required:true}},nil
}
func(p *plugin) OnAdoptCamera(cam cui.DiscoveredCamera,settings map[string]any)(map[string]any,error){
 ip,_:=settings["lanIP"].(string)
 if !validIP(ip){return nil,errors.New("private IPv4 required")}
 ds,err:=p.discover();if err!=nil{return nil,err}
 var d wyzeauth.Device;matches:=0
 for _,x:=range ds{if x.ID==cam.ID&&og(x){d=x;matches++}}
 if matches!=1{return nil,errors.New("OG identity not uniquely present in account")}
 p.mu.Lock();defer p.mu.Unlock()
 for _,c:=range p.cameras{if c.NativeID()==d.ID{return nil,errors.New("OG already adopted")}}
 m,err:=p.addresses();if err!=nil{return nil,err}
 if err=assignAddress(m,d.ID,ip);err!=nil{return nil,err}
 data,err:=json.Marshal(m);if err!=nil{return nil,err}
 if err=p.Storage.SetValue("cameraAddresses",string(data));err!=nil{return nil,err}
 return map[string]any{"name":d.Name,"nativeId":d.ID,"isCloud":false,"type":"camera","info":map[string]any{"manufacturer":"Wyze","model":d.Model},"sources":[]map[string]any{{"name":"HD Stream","role":"high-resolution","urls":[]string{"cui://","cui://talk"},"useForSnapshot":true,"hotMode":false,"preload":false}}},nil
}

 // availableOG filters by stable identity, never by nickname or list position.
 // Ambiguous duplicate IDs are excluded until the account inventory is consistent.
func availableOG(ds []wyzeauth.Device,adopted map[string]bool)[]cui.DiscoveredCamera{
 counts:=map[string]int{}
 for _,d:=range ds{counts[d.ID]++}
 out:=[]cui.DiscoveredCamera{}
 for _,d:=range ds{
  if og(d)&&counts[d.ID]==1&&!adopted[d.ID]{
   out=append(out,cui.DiscoveredCamera{ID:d.ID,Name:d.Name,Manufacturer:"Wyze",Model:d.Model})
  }
 }
 return out
}
func assignAddress(m map[string]string,id,ip string)error{
 if m==nil || !validIP(ip){return errors.New("invalid private IPv4 assignment")}
 for other,addr:=range m{
  if other!=id && addr==ip{return errors.New("LAN IP already assigned to another OG; verify addresses")}
 }
 m[id]=ip
 return nil
}
