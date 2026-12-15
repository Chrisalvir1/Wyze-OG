package gwell
import "testing"
func TestExactDevice(t *testing.T){
 ds:=[]DeviceInfo{{Name:"GW_A",TID:1},{Name:"GW_B",TID:2}}
 d,err:=exactDevice(ds,"GW_B")
 if err!=nil || d.TID!=2{t.Fatal("wrong target")}
 if _,err:=exactDevice(ds,"GW_MISSING");err==nil{t.Fatal("missing target accepted")}
 if _,err:=exactDevice(append(ds,ds[1]),"GW_B");err==nil{t.Fatal("duplicate target accepted")}
 if _,err:=exactDevice([]DeviceInfo{{Name:"GW_A"}},"GW_A");err==nil{t.Fatal("zero TID accepted")}
}
