package wyzeauth

import (
 "context"
 "encoding/json"
 "errors"
 "net/netip"
 "strings"
)

// Legacy device-list endpoint and wire fields are documented by the
// public wyze-sdk ApiServiceClient.get_object_list implementation.
const devicesURL = "https://api.wyzecam.com/app/v2/home_page/get_object_list"

type Device struct {
 ID string `json:"mac"`
 Name string `json:"nickname"`
 Model string `json:"product_model"`
 IP string `json:"ip"`
}

func (c *Client) Devices(ctx context.Context, access string) ([]Device,error) {
 if strings.TrimSpace(access)=="" {return nil,errors.New("account access token required")}
 phone,err:=randomID()
 if err!=nil{return nil,err}
 body,err:=json.Marshal(map[string]any{
 "access_token":access,"app_name":"com.hualai","app_ver":"com.hualai___2.19.14",
 "app_version":"2.19.14","phone_id":phone,"phone_system_type":"2",
 "sc":"a626948714654991afd3c0dbd7cdb901","sv":"c417b62d72ee44bf933054bdca183e77",
 "ts":c.now().UnixMilli(),
 })
 if err!=nil{return nil,err}
 var result struct {
 Code json.RawMessage `json:"code"`
 Data *struct { Devices []Device `json:"device_list"` } `json:"data"`
 }
 if err=c.post(ctx,devicesURL,body,nil,&result);err!=nil{return nil,err}
 if (string(result.Code)!="1" && string(result.Code)!=`"1"`) || result.Data==nil || result.Data.Devices==nil{return nil,errors.New("Wyze device listing unsuccessful or unexpected response")}
 devices:=make([]Device,0)
 for _,d:=range result.Data.Devices {
  if devicePattern.MatchString(d.ID){devices=append(devices,d)}
 }
 return devices,nil
}

// MatchLAN never guesses from a MAC, camera model, or list order.
// Cloud-reported IP can be absent or stale; it is only a discovery hint.
func MatchLAN(devices []Device, address string)(Device,error){
 ip,err:=netip.ParseAddr(address)
 if err!=nil || !ip.Is4() || !ip.IsPrivate(){return Device{},errors.New("a private IPv4 address is required")}
 var match Device
 count:=0
 for _,d:=range devices{
  candidate,e:=netip.ParseAddr(d.IP)
  if e==nil && candidate==ip && devicePattern.MatchString(d.ID){match=d;count++}
 }
 if count!=1{return Device{},errors.New("no unique GW_ device matches the reported LAN IP; select its exact ID manually")}
 return match,nil
}
