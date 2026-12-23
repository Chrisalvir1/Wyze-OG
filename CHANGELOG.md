# Changelog

## 0.1.1

- Published native binaries for Apple Silicon (`darwin/arm64`), Intel Macs (`darwin/amd64`), and Windows x64 (`windows/amd64`). Apple Silicon is hardware-validated; Intel Mac and Windows x64 builds are cross-compiled and awaiting community hardware testing.
- Use Windows file locking (`LockFileEx`), reparse-point checks, and per-user DPAPI protection for cached Wyze credentials.
- Update Camera.UI CLI (`0.2.11`), TypeScript SDK (`1.5.7`), Go SDK (`1.5.10`), RPC (`1.1.9`), Pion RTP (`1.10.6`), and `golang.org/x/sys` (`0.51.0`).

## 0.1.0

First stable release for macOS ARM64 and Wyze Cam OG (GW_GC1).

- Native Go Gwell transport with H.264 1080p and PCMU 16 kHz audio published through a private loopback RTSP source (no FFmpeg, no extra go2rtc).
- Spotlight light sensor with readback confirmation (validated in Apple Home).
- Siren control registered even when Wyze reports a null state; uses the observed capability IID and does not block on missing readback. Export it to MQTT only; disable its HomeKit export in Camera.UI.
- Talk (two-way audio): TalkbackInterface with a private RTSP backchannel, AMR-NB MR122 encoder, speaker announce header at 16 kHz and microphone open/close commands. Validated audible on the OG speaker; audio quality depends on the 8 kHz source from go2rtc.
- New cameras are adopted with cui://talk. Cameras adopted earlier need cui://talk added to the HD Stream URLs.
- Known limits: closing the speaker still times out waiting for the camera acknowledgement. Home Assistant TTS uses the included media_player integration and an authenticated HTTPS endpoint. The owner confirmed audible TTS on the OG.

## 0.1.0-beta.4 (local candidate)

- Register the OG spotlight as a Camera.UI light sensor assigned to its camera after verifying the GW_GC1 spotlight state. Use the spotlight capability IID reported by Wyze for on/off, then read back actual state before reporting success. No HomeKit 4K code or pairing changes. Hardware and Apple Casa validation pending.

## 0.1.0-beta.3 (installed experimental)

- Experimental Go RTSP loopback with native H.264 and candidate PCMU mono 16 kHz from length-prefixed Gwell audio. Requires observed audio and SPS/PPS/IDR before serving. Hardware validation pending. A camera without recognized audio will time out.
- Correct control-channel KCP acknowledgments. Add media watchdog, per-attempt counters, split-record tests and local two-track RTP playback test. Exclude private notes from npm.
- Talk, TTS, light and siren hardware integration remain pending.

## 0.1.0-beta.2 (unreleased)

- Experimental shared upstream: one Gwell session per camera, independent of HTTP reader churn, bounded fan-out, fresh SPS per reader and automatic reconnect with bounded backoff. No new video runtime dependency or camera identity changes.
- Synthetic concurrent-reader and recovery tests pass. The matching beta.2 binary is installed on the Mac mini; a six-second RTSP passthrough probe succeeded, while host logs also show producer EOFs, Frame Worker restarts, HomeKit live-stream FFmpeg failures with empty RTP output, and snapshot timeouts. Sustained recovery is not verified.
- Audio is still not implemented. HomeKit AAC-ELD negotiation was observed, but FFmpeg rejected the second RTP output (audio) before sending either track. No HomeKit 4K change was made.

## 0.1.0-beta.1 (unreleased)

- Native Go Gwell video diagnostic verified on Apple Silicon with Wyze Cam OG.
- Private local HTTP diagnostic and account token reuse.
- Recovery supervisor and SDK control adapters under development.
- First beta target: darwin/arm64. Not published or ready for installation.
- Added experimental Camera.UI SDK discovery and adoption with stable GW_GC1 native IDs and persisted LAN addresses.
- Added host-managed reusable loopback HTTP source and incremental SPS/start-code gate, with synthetic tests; no extra go2rtc process.
- Added native camera lifecycle hooks and basic reconnect cooldown. Full host recovery and exact Gwell framing remain unverified.
- Added gated GitHub Actions packaging and beta publication workflow. No npm release or stable latest tag has been created.
- Hardened multi-OG discovery and address assignment; added synthetic concurrent source isolation and duplicate-identity tests. Hardware concurrency validation remains pending.
- Verified Camera.UI CLI v0.2.8 production bundle on Apple Silicon with Node.js 26.15.0 and npm 11.21.3. Contract validation passed, protocol level 2, 11 MB native binary and 14 KB bundle archive. npm reported zero vulnerabilities in that local install. Logo remains missing; host installation and runtime validation remain pending.
- First real Camera.UI host smoke test (2026-12-15): user confirmed local beta installation, active plugin UI and visible live video from an adopted Wyze Cam OG on Mac mini. Sustained playback, exact stream properties, recording, recovery, audio and controls remain unverified.
