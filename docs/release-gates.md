# Release gates: 0.1.0-beta.3 candidate

Status: NOT approved for public distribution or production installation. Experimental SDK entrypoint and native bundle exist, and one real host live-video smoke test succeeded. Follow-up Mac mini logs show a producer EOF coinciding with a worker restart, Frame Worker restarts, HomeKit live-stream FFmpeg failures with empty RTP output, and snapshot timeouts. A later six-second RTSP passthrough probe succeeded; sustained streaming and recovery remain unverified.

Package name @chrisalvir1/camera-ui-wyze-og, platform package @chrisalvir1/camera-ui-wyze-og-darwin-arm64. Apple Silicon only for beta. Camera.UI store requires camera-ui-plugin keyword and package name prefix; enable beta versions to see prereleases. Official CLI v0.2.8 produces bundle.zip, contract metadata and platform package; platform package must be published before parent. See https://docs.cameraui.com/plugins/ and https://github.com/cameraui/cli/blob/v0.2.8/src/commands/publish.ts .

The new CI workflow bundles and packs both packages for inspection only. It resolves missing lockfiles into an artifact; maintainers must commit those exact verified go.mod, go.sum and package-lock.json before a reproducible release. SDK Go v1.5.6 and JS v1.5.5, CLI v0.2.8, TS 5.9.3 remain pinned until the registry and SDK protocol compatibility are validated; do not blindly upgrade. Run dependency review and vulnerability scans. No npm publication credentials are requested or configured. After all gates pass, enable a separately reviewed protected publish job using npm trusted publishing (each platform and parent package must be authorized), publish beta not latest. Private GitHub repos cannot produce public npm provenance. First publish/bootstrap and scope ownership may need npm account action. Never store secrets in repo.

Required before release:
- Verify offline go2rtc prefix fix, actual host bundled go2rtc, correct Gwell AV framing and timing; no diagnostic FFmpeg dependency.
- Wire persistent camera discovery/adoption, native source lifecycle and stable identities to SDK; use host go2rtc only, no independent runtime daemon.
- Test reconnect, camera restart, host restart, power interruption, token refresh and rate-limit handling, no duplicate streams. The new OS-owned cache lock is crash-safe for new binaries, but do not run old diagnostic binaries concurrently during migration; old lock directory is no longer used. Validate on Mac mini, not just M2 diagnostic.
- Test snapshots, motion, HKSV, actual spotlight/siren controls and MQTT exports; implement and test microphone, Talk and HA TTS as requested. Do not advertise unsupported functions.
- Verify third-party Gwell copyright and MIT notice before public packaging; see internal/gwell/UPSTREAM.md. No credentials or private video may be included.
- Review package contents and native architecture; verify local installation using official CLI deploy in isolated Camera.UI, then beta registry install and update/rollback without changing existing cameras.
- Camera.UI service autostart without user login must be verified separately on the Mac mini; plugin cannot guarantee host boot.

No main/production changes. No tag or npm release created. CI artifacts are candidates for inspection, not installation.

## Protected publishing workflow

publish-beta.yml is now wired to beta tags and an explicit repository approval variable; docs/release-evidence.json defaults every required gate to false and scripts/check-release.mjs rejects missing evidence. The publish job uses a separate npm-beta environment, OIDC, and the exact archive from the verified build job. Configure environment approval, scope ownership, and npm trusted publishers for both packages (or approved bootstrap) before enabling. Publish the platform first. If platform publish succeeds but parent fails, inspect registry and recover deliberately; do not overwrite immutable versions. No public release or tag has been created, and the workflow is not yet promoted to main. Verify npm authentication and CLI version on actual runners.

Official Camera.UI Wyze plugin README explicitly excludes Gwell live streaming (OG, OG Telephoto, OG 2025, Pan v4): https://github.com/cameraui/plugins/tree/main/camera-ui-wyze . Our native transport is distinct and must not replace or conflict with the official plugin. Its camera implementation uses SDK StreamUrl with discovered sources without fixed URL, confirming the integration pattern. The official Reolink Go plugin provides a model for lifecycle and persistent loopback bridge; it does not prove our integration. No copied official plugin code.

## SDK wiring checkpoint

The previous entrypoint rejection is replaced by an experimental SDK discovery/adoption and camera lifecycle implementation. Account credentials use host storage; masking is not encryption. The cache is separate from the MacBook diagnostic cache. Each camera returns a private loopback HTTP URL to host go2rtc. An incremental SPS gate normalizes the start; it does not remove embedded vendor headers or recreate timestamps. One reader per camera, fresh Mars grant reuse for ten minutes and basic five-second reconnect cooldown are experimental. The separate supervisor exponential-backoff routine is not wired here. The host must reopen the source after EOF and request a new URL after process restart. Connect indicates source configuration, not proven media health. All release gates remain false; SDK compilation and actual host playback still pending. No sensors, audio, snapshots or HKSV are claimed. The opening historical entrypoint blocker is superseded by this checkpoint, not by a validated installation.

Release sequence: validate on develop, review and merge to main, finalize README and CHANGELOG, commit exact lockfiles, create matching version tag on main, publish GitHub prerelease and npm beta after protected checks, verify store install/upgrade. Stable latest requires a separate stable release and version, not a beta. No tags or releases are created during development.

## Local bundle validation (2026-12-15)

User terminal confirmed a successful Apple Silicon production build with Node.js 26.15.0 and npm 11.21.3: 33 installed packages, npm audit reported zero vulnerabilities, native Go build and contract validation passed, protocolLevel 2, one darwin-arm64 optional platform package, 11 MB native binary, 14 KB bundle.zip. Only logo.png is missing. This is build evidence, not a host compatibility or hardware concurrency test. Workflows now request Node 26.15.0; hosted runner availability and npm version must still be verified. Exact local go.mod/go.sum/package-lock.json must be committed before locked CI; no release gates are marked passed. Next test: CLI local deploy to isolated Camera.UI instance, then real OG discovery and stream playback using host go2rtc. Do not upload credentials or local bundle outputs.

## First real Camera.UI host smoke test (2026-12-15)

User reported working video and provided screenshots of the running local v0.1.0-beta.1 plugin and its adopted camera in Camera.UI live view. CLI authentication and local deployment to the Mac mini succeeded. This confirms a working first host video path as observed by the user, using the plugin architecture intended for host-managed go2rtc. No screenshot, private imagery, LAN address, credentials or tokens are stored here. No independent packet capture, codec/latency inspection, sustained playback, host or camera restart, simultaneous camera test, snapshots, recording, HomeKit/HKSV, MQTT, audio or controls were validated by this evidence. All publication gates remain unchanged. Next perform non-disruptive playback/reopen tests and inspect stream diagnostics, then test the OG-only recovery and recording path before any whole-host restart. The installed experimental beta is local, not an npm release.

## Beta.2 stream lifecycle candidate

User reported repeated Connecting/Online/Error in Camera.UI and no Apple Casa live video. HomeKit log for newly published H264 accessory records go2rtc snapshot timeout, Camera.UI snapshot fallback, AAC-ELD negotiation and FFmpeg empty second RTP output (exit 234), then zero video/audio packets. These are distinct from the previous successful initial host smoke test. NewShared decouples one upstream from HTTP readers, bounds fan-out to eight readers, disconnects slow readers, requires fresh SPS per reader, retries with bounded delay and closes old readers at upstream failure. It starts on first request and remains warm until plugin stop. Host must reopen its consumer. No audio track added and no HomeKit changes. Do not assert this fixes the HomeKit audio failure, framing or sustained camera health. Verify with actual host and logs.

## Release candidate 0.1.0

The owner confirmed Talk and Home Assistant TTS on the OG. Record only observed
results in release-evidence.json. The pinned upstream tree has no separate
license or notice file. Confirm the full Gwell permission and copyright notice
before public redistribution. An in-place update of the original installation
still needs evidence for camera and source IDs, HomeKit pairing and visible clips.

Configure npm Trusted Publishing for both scoped packages with the GitHub
repository, workflow filename `publish-latest.yml` and environment `npm-latest`.
The workflow publishes the ARM64 package first, verifies both npm latest
versions, then creates the latest GitHub Release. Keep the tag aligned with main
and the package manifest. A public npm query returning 404 does not establish
whether the owner has a private package or Trusted Publisher configuration.
