package gwell
import ("net";"testing")
func TestLocalMediaPeer(t *testing.T) {
 s:= &Session{cfg:SessionConfig{CameraLanIP:"192.168.1.10"}}
 for _, tc:=range []struct{ip string; want bool}{{"192.168.1.10",true},{"192.168.1.11",false},{"8.8.8.8",false}} {
 if got:=s.localMediaPeer(&net.UDPAddr{IP:net.ParseIP(tc.ip),Port:6789});got!=tc.want {t.Errorf("peer %s: %v",tc.ip,got)}
 }
 if s.localMediaPeer(nil) {t.Fatal("nil peer accepted")}
}
