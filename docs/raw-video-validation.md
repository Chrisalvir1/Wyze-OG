# Raw video validation

The 20-second Apple Silicon hardware diagnostic reported 3,352,788 received bytes and seven each of SPS/PPS/IDR candidates (user-provided terminal output). This is evidence of local-peer H.264 candidate receipt, not yet proof of decoder compatibility or a full independent LAN audit.

Use -out with a new file path to opt in to saving exact stream bytes. Existing paths are rejected; newly created files have owner-only permissions (0600). No transcoding or container mux is performed. Output may be partial if negotiation or writing fails or the watchdog exits; never commit video or credentials. Default behavior saves nothing. Use a private temporary directory outside the repo. Validate with ffprobe and ffmpeg (decode to null); these are diagnostic tools only and are not runtime plugin dependencies. Capture UDP header summaries independently on the routed interface. Camera firmware cloud activity, cloud signaling, and Apple remote access are separate from plugin media flow.

## Hardware result: 2026-12-15, Apple Silicon M2

User terminal output for the second 20-second diagnostic: 3,421,774 bytes, SPS=7, PPS=7, IDR=7. FFprobe 9.1 reports codec=h264, profile=High, width=1920, height=1080, r_frame_rate=40/1. FFmpeg with -v error -xerror -f null - returned to the prompt without reporting decode errors. Approximate bitrate over the requested 20 seconds is 1.37 Mbit/s. The raw stream has no original container timestamps, so 40/1 is a nominal/guessed rate, not measured capture FPS. Count decoded frames and inspect codec level on the existing sample without logging in again. Account token cache was used in the invocation, but a second real reuse and refresh have not been verified. No raw footage or credentials are stored in Git. Independent packet capture, extended stability and HomeKit compliance remain open.

## Native HTTP playback result

User terminal and screenshot confirmed offline HTTP replay and a subsequent live 60-second session. Live output: 10,127,667 bytes, SPS=20, PPS=20, IDR=20; approximately 1.35 Mbit/s over requested capture. FFplay rendered the image. Its filter warning reports chroma-location metadata change and NOPTS; not a fatal decode failure. Timestamp generation and long-run stability still need work. Reuse of cached account tokens succeeded without credentials being entered; refresh itself remains unverified. The user screenshot and actual video are not committed.
