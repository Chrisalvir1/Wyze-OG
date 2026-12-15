package transport

import (
 "context"
 "errors"
 "net"
 "net/netip"
 "time"
)

// DialLAN accepts a literal private, link-local or loopback IP and explicit port.
// It does not discover devices or authenticate a Gwell session.
func DialLAN(ctx context.Context, peer netip.AddrPort) (*net.UDPConn, error) {
 ip := peer.Addr().Unmap()
 if !ip.IsValid() || peer.Port() == 0 || !(ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLoopback()) {
  return nil, errors.New("invalid local camera endpoint")
 }
 d := net.Dialer{}
 c, err := d.DialContext(ctx, "udp", peer.String())
 if err != nil { return nil, err }
 return c.(*net.UDPConn), nil
}

// Exchange performs one request/response on an exclusively owned UDP socket.
// A successful response is not proof of authentication. The caller must validate it.
func Exchange(ctx context.Context, c *net.UDPConn, request, response []byte, timeout time.Duration) (int, error) {
 if len(request) == 0 || len(response) == 0 || timeout <= 0 { return 0, errors.New("invalid exchange parameters") }
 if err := ctx.Err(); err != nil { return 0, err }
 deadline := time.Now().Add(timeout)
 if end, ok := ctx.Deadline(); ok && end.Before(deadline) { deadline = end }
 if err := c.SetDeadline(deadline); err != nil { return 0, err }
 finished := make(chan struct{})
 stop := context.AfterFunc(ctx, func() { _ = c.SetDeadline(time.Now()); close(finished) })
 defer func() { if !stop() { <-finished }; _ = c.SetDeadline(time.Time{}) }()
 if _, err := c.Write(request); err != nil { if ctx.Err()!=nil { return 0,ctx.Err() }; return 0,err }
 n, err := c.Read(response)
 if ctx.Err()!=nil { return 0,ctx.Err() }
 return n,err
}

// Run retries a single session until cancellation, with capped backoff.
// Sessions must honor ctx and release all resources before returning.
func Run(ctx context.Context, initial, maximum time.Duration, session func(context.Context) error) error {
 if initial <= 0 || maximum < initial || session == nil { return errors.New("invalid retry policy") }
 delay := initial
 for ctx.Err()==nil {
  _ = session(ctx)
  if ctx.Err()!=nil { break }
  timer := time.NewTimer(delay)
  select { case <-ctx.Done(): timer.Stop(); return ctx.Err(); case <-timer.C: }
  if delay > maximum/2 { delay = maximum } else { delay *= 2 }
 }
 return ctx.Err()
}
