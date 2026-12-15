// Package gwellbridge adapts the imported protocol to a native video sink.
package gwellbridge

import (
 "errors"
 "io"
 "net/netip"
 "strings"

 "github.com/Chrisalvir1/Wyze-OG/internal/gwell"
)

type Config struct {
 DeviceID, LANIP, AccessID, AccessToken string
}

// New validates the local target and supplied credentials without opening a socket.
// The upstream session may still use cloud signaling or relay fallback.
func New(c Config, sink io.Writer) (*gwell.Session, error) {
 ip, err := netip.ParseAddr(c.LANIP)
 if err != nil || !ip.IsPrivate() || !ip.Is4() {
  return nil, errors.New("a private IPv4 camera address is required")
 }
 if strings.TrimSpace(c.DeviceID)=="" || c.AccessID=="" || c.AccessToken=="" || sink==nil {
  return nil, errors.New("device ID, credentials and video sink are required")
 }
 token, err := gwell.ParseAccessToken(c.AccessID,c.AccessToken)
 if err != nil { return nil, errors.New("invalid Gwell credentials") }
 return gwell.NewSession(gwell.SessionConfig{Token:token, CameraLanIP:ip.String(), H264Writer:sink}),nil
}
