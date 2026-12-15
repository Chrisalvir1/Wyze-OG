package main
import (
 "testing"
 "github.com/Chrisalvir1/Wyze-OG/internal/wyzeauth"
)
func TestMultipleOGDiscovery(t *testing.T){
 ds:=[]wyzeauth.Device{
  {ID:"GW_GC1_A",Name:"Room",Model:"GW_GC1"},
  {ID:"GW_GC1_B",Name:"Room",Model:"GW_GC1"},
  {ID:"GW_GC2_C",Name:"Other",Model:"GW_GC2"},
 }
 got:=availableOG(ds,nil)
 if len(got)!=2 || got[0].ID!="GW_GC1_A" || got[1].ID!="GW_GC1_B"{t.Fatalf("distinct OG cameras missing: %+v",got)}
 got=availableOG(ds,map[string]bool{"GW_GC1_A":true})
 if len(got)!=1 || got[0].ID!="GW_GC1_B"{t.Fatal("new camera hidden or duplicate existing camera")}
 ds=append(ds,ds[1])
 if got=availableOG(ds,nil);len(got)!=1 || got[0].ID!="GW_GC1_A"{t.Fatal("ambiguous identity was offered")}
}
func TestIndependentAddresses(t *testing.T){
 m:=map[string]string{}
 if err:=assignAddress(m,"GW_GC1_A","192.168.1.10");err!=nil{t.Fatal(err)}
 if err:=assignAddress(m,"GW_GC1_B","192.168.1.11");err!=nil{t.Fatal(err)}
 if err:=assignAddress(m,"GW_GC1_B","192.168.1.10");err==nil{t.Fatal("duplicate address accepted")}
 if m["GW_GC1_A"]!="192.168.1.10" || m["GW_GC1_B"]!="192.168.1.11"{t.Fatal("existing assignment changed")}
 if err:=assignAddress(m,"GW_GC1_A","192.168.1.12");err!=nil{t.Fatal(err)}
 if m["GW_GC1_B"]!="192.168.1.11"{t.Fatal("unrelated assignment changed")}
}
