// Package gwellbridge adapts the imported protocol to a native video sink.
package gwellbridge

import (
	"errors"
	"io"
	"net/netip"
	"strings"
	"time"

	"github.com/Chrisalvir1/Wyze-OG/internal/gwell"
)

type Config struct {
	DeviceID, LANIP, AccessID, AccessToken string
	KeepAVHeader                           bool
	ViewerAV                               <-chan []byte
	ViewerReply                            func([]byte)
	StreamDuration                         time.Duration
	MediaIdleTimeout                       time.Duration
}

// New validates the local target and supplied credentials without opening a socket.
// The session uses cloud signaling, with media restricted to the configured local peer.
func New(c Config, sink io.Writer) (*gwell.Session, error) {
	ip, err := netip.ParseAddr(c.LANIP)
	if err != nil || !ip.IsPrivate() || !ip.Is4() {
		return nil, errors.New("a private IPv4 camera address is required")
	}
	if strings.TrimSpace(c.DeviceID) == "" || c.AccessID == "" || c.AccessToken == "" || sink == nil {
		return nil, errors.New("device ID, credentials and video sink are required")
	}
	token, err := gwell.ParseAccessToken(c.AccessID, c.AccessToken)
	if err != nil {
		return nil, errors.New("invalid Gwell credentials")
	}
	return gwell.NewSession(gwell.SessionConfig{Token: token, CameraLanIP: ip.String(), KeepAVHeader: c.KeepAVHeader, ViewerAV: c.ViewerAV, ViewerReply: c.ViewerReply, H264Writer: sink, DeviceName: c.DeviceID, StreamDuration: c.StreamDuration, MediaIdleTimeout: c.MediaIdleTimeout}), nil
}
