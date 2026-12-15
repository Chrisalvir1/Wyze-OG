# Transport development status

Implemented: isolated local UDP sockets, per-exchange deadlines and cancellation, clearing stale deadlines, bounded retry delay and rejection of non-local endpoints. These are independent building blocks; no camera session is claimed.

Verified: three loopback unit tests in Linux amd64 with Go 1.23.2 and the race detector. This does not verify the SDK build (Go 1.27), macOS runtime, camera authentication or real video.

Remaining: wire protocol framing and validated response parsing, authorized Wyze authentication and refresh, negotiated session keys, KCP/MTP transport, device discovery and per-camera lifecycle, media integration and verified sensor capabilities. The SDK entry point deliberately rejects camera configuration until the transport is implemented. Never deploy to production or publish to npm in this state.
