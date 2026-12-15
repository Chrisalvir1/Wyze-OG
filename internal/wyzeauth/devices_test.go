package wyzeauth

import (
 "context"
 "encoding/json"
 "net/http"
 "testing"
)

func TestDevices(t *testing.T){
 c:=fake(t,func(r *http.Request)string{
  if r.URL.String()!=devicesURL {t.Fatal("unexpected endpoint")}
  var body map[string]any
  if json.NewDecoder(r.Body).Decode(&body)!=nil || body["access_token"]!="synthetic-token" || body["sv"]!="c417b62d72ee44bf933054bdca183e77"{t.Fatal("invalid device request")}
  return `{"code":"1","data":{"device_list":[{"mac":"GW_TEST","nickname":"OG","product_model":"TEST","ip":"192.168.1.10"},{"mac":"other"}]}}`
 })
 ds,err:=c.Devices(context.Background(),"synthetic-token")
 if err!=nil || len(ds)!=1 || ds[0].ID!="GW_TEST"{t.Fatal("device list failed")}
}
func TestDeviceListFailure(t *testing.T){
 c:=fake(t,func(*http.Request)string{return `{"code":"1000","data":null}`})
 if _,err:=c.Devices(context.Background(),"synthetic");err==nil{t.Fatal("accepted API error")}
}
func TestMatchLAN(t *testing.T){
 ds:=[]Device{{ID:"GW_A",IP:"192.168.1.10"},{ID:"GW_B",IP:"192.168.1.11"}}
 d,err:=MatchLAN(ds,"192.168.1.11")
 if err!=nil || d.ID!="GW_B"{t.Fatal("incorrect device")}
 for _,ip:=range []string{"192.168.1.12","8.8.8.8","invalid"}{if _,err:=MatchLAN(ds,ip);err==nil{t.Fatal("accepted invalid or unmatched IP")}}
 ds=append(ds,Device{ID:"GW_C",IP:"192.168.1.11"})
 if _,err:=MatchLAN(ds,"192.168.1.11");err==nil{t.Fatal("accepted ambiguous match")}
}
