# Changelog

## 0.1.0-beta.2 (unreleased)

- Experimental shared upstream: one Gwell session per camera, independent of HTTP reader churn, bounded fan-out, fresh SPS per reader and automatic reconnect with bounded backoff. No new video runtime dependency or camera identity changes.
- Added synthetic concurrent-reader and upstream recovery tests; physical validation pending. Audio is still not implemented; HomeKit logs showed AAC-ELD negotiation followed by an empty RTP output and zero transmitted video packets. Do not treat this change as an audio fix.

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
