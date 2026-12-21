package hoststream

import (
	"bytes"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"
)

// ServePlayback exposes bounded PCM upload on an explicitly configured TLS listener.
func (t *TalkbackServer) ServePlayback(address, token, cert, key string) (*http.Server, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil || port == "0" || len(token) < 32 || cert == "" || key == "" {
		return nil, errors.New("invalid speaker TLS configuration")
	}
	ip, err := netip.ParseAddr(host)
	if err != nil || (!ip.IsPrivate() && !ip.IsLoopback()) {
		return nil, errors.New("speaker must bind to a private address")
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return nil, errors.New("could not bind speaker listener")
	}
	expected := sha256.Sum256([]byte("Bearer " + token))
	server := &http.Server{
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       12 * time.Second,
		WriteTimeout:      60 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			actual := sha256.Sum256([]byte(r.Header.Get("Authorization")))
			if subtle.ConstantTimeCompare(actual[:], expected[:]) != 1 {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			if r.Method != http.MethodPost || r.URL.Path != "/play" ||
				strings.TrimSpace(r.Header.Get("Content-Type")) != "application/octet-stream" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			const limit = 32000 * 30
			pcm, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
			if err != nil || len(pcm) == 0 || len(pcm)%2 != 0 {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if err := t.PlayPCM(r.Context(), bytes.NewReader(pcm)); err != nil {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		}),
	}
	go func() {
		defer listener.Close()
		if err := server.ServeTLS(listener, cert, key); err != nil && !errors.Is(err, http.ErrServerClosed) && t.hooks.Report != nil {
			t.hooks.Report("OG speaker TLS listener stopped")
		}
	}()
	return server, nil
}
