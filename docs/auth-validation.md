# Native Wyze authentication (experimental)

The Go client implements the developer login and refresh requests documented at https://support.wyze.com/hc/en-us/articles/16129834216731-Creating-an-API-Key.
Mars registration is an experimental compatibility implementation based on the upstream bridge's wyze-api/main.py and the public shauntarves/wyze-sdk WpkNetServiceClient / RequestVerifier behavior. It is not an officially documented developer endpoint. No user credentials are committed.

The auth-check command performs HTTPS login only by default; optional -device requires the exact GW_ identifier reported by Wyze, not a guessed MAC. No media is opened, no tokens are printed or persisted. MFA is explicitly unsupported and fails closed. Refresh exists as a client method; persistent token lifecycle is not implemented yet.

Run mock tests and go vet before using real credentials. Use newly rotated credentials, enter them locally, never put them in shell history or Git. Avoid repeated login (rate limited). Hardware session, target identity selection, LAN packet capture, concurrency and Camera.UI streaming adapter are still outstanding. Do not publish npm.
