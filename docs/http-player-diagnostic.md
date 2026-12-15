# HTTP player diagnostics

Two manual FFplay attempts returned connection refused. Only the client terminal was supplied, so listener expiry versus another process exit is not established. The prior diagnostic waited only 45 seconds for a consumer and generated a new port/path each time.

Use -play to spawn FFplay without a shell, with the actual loopback URL and no WYZE_ credential environment variables. The program reports consumer connection or early player exit. The optional -replay SAMPLE -play mode serves an existing sample through the same HTTP implementation, without authenticating or connecting to a camera. Offline replay is paced approximately, not a native timestamp test. The player is diagnostic only, not a plugin runtime dependency. Existing HTTP endpoint remains single-consumer, loopback-only and bounded. No changes to SDK registration, production or main. The new tests have not been executed on Apple Silicon yet.
