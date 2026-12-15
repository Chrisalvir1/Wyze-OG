# Apple Silicon validation

Current target for testing: native macOS arm64 only. Intel remains a future compatibility target.

The Gwell bridge validates a private IPv4 address and externally supplied credentials, and constructs a session with a raw H.264 writer. It does not implement Wyze cloud login, a Camera.UI stream URL, or a strict LAN-only guarantee. The imported session can use relay fallback and its concurrent Close lifecycle needs auditing before SDK activation. Do not expose credentials in logs or commit them.

CI runs protocol and bridge tests with the race detector, SDK tests, vet and a native build. Hardware tests still require a real camera: authenticated session, sustained video, reconnect, concurrent viewers, and no video transcoding. Do not publish to npm until licensing and hardware validation are complete.
