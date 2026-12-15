package transport

import (
 "context"
 "errors"
 "net"
 "net/netip"
 "testing"
 "time"
)

func TestExchangeAndDeadlineReset(t *testing.T) {
 server,err:=net.ListenUDP("udp",&net.UDPAddr{IP:net.IPv4(127,0,0,1)})
 if err!=nil { t.Fatal(err) }; defer server.Close()
 c,err:=DialLAN(context.Background(),server.LocalAddr().(*net.UDPAddr).AddrPort())
 if err!=nil { t.Fatal(err) }; defer c.Close()
 buf:=make([]byte,64)
 if _,err=Exchange(context.Background(),c,[]byte("first"),buf,20*time.Millisecond); err==nil { t.Fatal("expected timeout") }
 // Consume the first datagram, then echo the next one.
 _=server.SetDeadline(time.Now().Add(time.Second))
 if _,_,err=server.ReadFromUDP(buf); err!=nil { t.Fatal(err) }
 go func(){ b:=make([]byte,64); n,a,e:=server.ReadFromUDP(b); if e==nil { _,_=server.WriteToUDP(b[:n],a) } }()
 n,err:=Exchange(context.Background(),c,[]byte("second"),buf,time.Second)
 if err!=nil || string(buf[:n])!="second" { t.Fatalf("second exchange: %q %v",buf[:n],err) }
}

func TestPublicPeerRejected(t *testing.T) {
 if c,err:=DialLAN(context.Background(),netip.MustParseAddrPort("8.8.8.8:53")); err==nil { c.Close(); t.Fatal("accepted public peer") }
}

func TestRetryCancellation(t *testing.T) {
 ctx,cancel:=context.WithCancel(context.Background()); defer cancel()
 count:=0
 err:=Run(ctx,time.Millisecond,4*time.Millisecond,func(context.Context) error { count++; if count==3 { cancel() }; return errors.New("test") })
 if !errors.Is(err,context.Canceled) || count!=3 { t.Fatalf("count=%d err=%v",count,err) }
}
