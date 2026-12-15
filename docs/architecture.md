# Wyze OG — engineering baseline

Status: development only. Not installable or ready to publish.

## Design
A single Go plugin process managed by camera.ui, separate from HomeKit 4K. Use the official SDK contract and lifecycle. Keep vendor account authentication, device registry, cancellable Gwell sessions, and media delivery separate. Use the host's streaming pipeline if it supports an authenticated local publishing path. Otherwise evaluate an embedded RTSP endpoint. No video transcoding, Docker or mandatory standalone MediaMTX service in the target architecture.

## Reference findings and risks
Public descriptions of the Gwell/IoTVideo transport describe cloud-issued session credentials, LAN discovery, authenticated P2P transport and H.264 Annex B output. LAN video does not imply cloud-independent authentication. Reported stability issues include stale socket deadlines, dropped acknowledgments, and concurrent sessions interfering with each other. Do not assume all cameras or firmware revisions behave identically. The reference Go module declares Go 1.21 and no external modules; the accompanying Python requirements do not pin dependency versions. No reuse license was found at the reference repository root or Go module path, so no third-party implementation code has been imported. This project uses its own code and properly licensed SDK dependencies.

## Release gates
1. Complete the camera.ui manifest and build against a host-compatible SDK; lock all dependencies.
2. Implement account authentication using authorized credentials, device identity and validated local addresses. Never log tokens.
3. Implement and test Gwell transport, cancellation, bounded buffers and retry with backoff; verify TCP/UDP behavior on both macOS architectures.
4. Publish H.264 without encoding, measure startup time, latency, CPU, reconnect time and long-duration stability with real cameras.
5. Expose only verified hardware capabilities and events, then confirm HomeKit 4K consumes them. Motion, sound, spotlight, siren, power and two-way audio are candidates, not promised features. Verify HKSV independently.
6. Test signed-in and disconnected states, token expiration, camera restarts, multiple cameras, and macOS arm64/amd64 builds. Use a test server before production. Do not publish an incomplete plugin to npm.
