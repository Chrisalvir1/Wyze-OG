package main
import (
 "encoding/json"
 "testing"
)
func TestConfig(t *testing.T){
 b,err:=config("http://127.0.0.1:1111/test","diag","127.0.0.1:2222")
 if err!=nil{t.Fatal(err)}
 var c map[string]map[string]any
 if err=json.Unmarshal(b,&c);err!=nil{t.Fatal(err)}
 if c["api"]["listen"]!="" || c["webrtc"]["listen"]!="" || c["rtsp"]["listen"]!="127.0.0.1:2222" || c["streams"]["diag"]!="http://127.0.0.1:1111/test"{t.Fatal("isolation config incorrect")}
}
func TestFrames(t *testing.T){
 if got:=frames("frame=3\nframe= 80\nprogress=end\n");got!=80{t.Fatal(got)}
}
