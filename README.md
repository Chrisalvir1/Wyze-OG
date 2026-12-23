# Wyze OG for Camera.UI

> Version 0.1.1 is published on npm (`latest`) with native builds for **macOS Apple Silicon (`darwin/arm64`)**, **macOS Intel (`darwin/amd64`)**, and **Windows x64 (`windows/amd64`)**. Hardware validation has been completed on Apple Silicon; Intel Mac and Windows x64 builds are cross-compiled and still need real-world testing.

Native Go integration for Wyze Cam OG (GW_GC1), using Gwell signaling and local H.264 video. The intended runtime is a Camera.UI-managed plugin on macOS Apple Silicon; Camera.UI's own go2rtc handles RTSP and WebRTC distribution. No additional go2rtc service, Docker, Python, MediaMTX or FFmpeg runtime dependency.

## Status

Validated on a Wyze Cam OG with Camera.UI on macOS ARM64. The plugin delivers native H.264 at 1080p and mono PCMU at 16 kHz through the host's go2rtc. The owner verified Spotlight in Apple Home, two-way Talk, and TTS through the Wyze OG Speaker in Home Assistant. The siren was discovered over MQTT. Physical siren stop and retention of existing clips through an npm update still need verification.

## Installation and updates

After npm publication, look for `@chrisalvir1/camera-ui-wyze-og` in Camera.UI. For an existing install, use an in-place update for the same package and camera. Preserve the native ID, camera ID and source ID. Back up the installed plugin and verify existing clips before and after the update.

## Home Assistant speaker

Install the [Wyze OG Speaker integration](integrations/home-assistant/) to use `tts.speak` with the camera speaker. It sends audio over an authenticated local HTTPS endpoint and shares the same speaker as Talk. FFmpeg runs in Home Assistant for TTS decoding.

## Camera setup

The experimental setup uses the plugin settings to enter the Wyze developer API credentials and discover GW_GC1 cameras. Adoption asks for the private camera IPv4 address; reserve that address in DHCP. Do not share credentials in issues or source code. The host settings contain masked credentials (encryption at rest has not been verified), and the account token cache uses a private directory under the service user's home. MFA is not implemented; do not disable account protections just to test this plugin.

## Multiple OG cameras

The plugin is designed for multiple GW_GC1 cameras on one Wyze account, with per-device native IDs, LAN address assignments, Mars credentials and loopback sources. Rescan to discover newly added cameras; already adopted IDs are omitted. Discovery is cached for up to five minutes. Cameras with the same nickname remain distinct; duplicate IDs and conflicting saved IP addresses are rejected. Assign a DHCP reservation per camera. The SDK adoption path currently requires manual LAN IPv4 entry because the tested cloud response did not include IP. Multiple simultaneous real cameras, independent recovery and account-level session limits are not yet hardware-validated. Do not interpret synthetic tests as a guarantee of unlimited cameras. One account per plugin installation is the current design.

## Development

Run go mod tidy, go test -race ./..., and go vet ./... from the repo root. The package workflow builds the native binary and npm candidates for inspection. The repository package is private to prevent accidental root publication. See docs/release-gates.md and docs/release-evidence.json.

## Release policy

Stable builds use the `v0.1.0` tag from `main`. The stable GitHub Actions workflow verifies locked dependencies, tests, the ARM64 bundle and release evidence. It publishes the platform package before the parent package with npm Trusted Publishing. See [release gates](docs/release-gates.md).

## License and acknowledgements

Original project code is MIT. The imported Gwell code originates from wlatic/hacky-wyze-gwell at the revision recorded in internal/gwell/UPSTREAM.md. Public redistribution remains blocked pending verification of the complete upstream license notice. Wyze and Camera.UI are separate projects; this is an independent integration.
