# Wyze OG for Camera.UI

> Experimental development build — not yet available on npm. Do not install on a production server.

Native Go integration for Wyze Cam OG (GW_GC1), using Gwell signaling and local H.264 video. The intended runtime is a Camera.UI-managed plugin on macOS Apple Silicon; Camera.UI's own go2rtc handles RTSP and WebRTC distribution. No additional go2rtc service, Docker, Python, MediaMTX or FFmpeg runtime dependency.

## Status

Real hardware tests on Apple Silicon confirmed Wyze login, camera identity, Mars registration, 1080p H.264 High level 5.1 decode, account-token reuse and 60-second live loopback playback. The estimated effective capture rate in one sample was about 20 fps. The host SDK discovery, adoption and lifecycle are experimental; the Camera.UI/go2rtc path has not passed an end-to-end host test. No audio or sensor capability is advertised yet.

## Planned installation

Once the release gates pass, install @chrisalvir1/camera-ui-wyze-og from the Camera.UI plugin store. Enable prereleases for the first beta. The first target is macOS ARM64; Intel support is deferred until tested.

The experimental setup uses the plugin settings to enter the Wyze developer API credentials and discover GW_GC1 cameras. Adoption asks for the private camera IPv4 address; reserve that address in DHCP. Do not share credentials in issues or source code. The host settings contain masked credentials (encryption at rest has not been verified), and the account token cache uses a private directory under the service user's home. MFA is not implemented; do not disable account protections just to test this plugin.

## Multiple OG cameras

The plugin is designed for multiple GW_GC1 cameras on one Wyze account, with per-device native IDs, LAN address assignments, Mars credentials and loopback sources. Rescan to discover newly added cameras; already adopted IDs are omitted. Discovery is cached for up to five minutes. Cameras with the same nickname remain distinct; duplicate IDs and conflicting saved IP addresses are rejected. Assign a DHCP reservation per camera. The SDK adoption path currently requires manual LAN IPv4 entry because the tested cloud response did not include IP. Multiple simultaneous real cameras, independent recovery and account-level session limits are not yet hardware-validated. Do not interpret synthetic tests as a guarantee of unlimited cameras. One account per plugin installation is the current design.

## Development

Run go mod tidy, go test -race ./..., and go vet ./... from the repo root. The package workflow builds the native binary and npm candidates for inspection. The repository package is private to prevent accidental root publication. See docs/release-gates.md and docs/release-evidence.json.

## Release policy

Development on develop; merge verified changes to main before tagging. A GitHub prerelease v0.1.0-beta.1 and npm beta tag follow successful installation, restart, controls, audio, security and licensing checks. A stable GitHub Release and npm latest follow stable validation; do not move latest to a prerelease. Keep version, Git tag, CHANGELOG and npm package manifests aligned. The protected beta workflow builds the platform package before the parent package. No production package or release exists yet.

## License and acknowledgements

Original project code is MIT. The imported Gwell code originates from wlatic/hacky-wyze-gwell at the revision recorded in internal/gwell/UPSTREAM.md. Public redistribution remains blocked pending verification of the complete upstream license notice. Wyze and Camera.UI are separate projects; this is an independent integration.
