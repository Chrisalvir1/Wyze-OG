# Device discovery diagnostic

After successful developer login, the native client queries the legacy account object-list endpoint using the wire contract from https://github.com/shauntarves/wyze-sdk/blob/master/wyze_sdk/service/api_service.py and filters exact GW_ identifiers as the upstream Gwell bridge does. No control operations or video requests are sent.

Use wyze-auth-check -list -ip CAMERA_PRIVATE_IP to list GW_ devices and identify a unique match. The reported IP may be absent or stale and is not proof of physical camera identity. If no unique match exists, manually verify the device name/model in Wyze. Do not guess an identifier from an Ethernet MAC. Optional -device EXACT_ID -register requests fresh Mars credentials and discards them at process exit. No account tokens are printed.

Device identifiers and nicknames are private metadata; redact them before sharing logs if desired. Tests use synthetic responses; real API and hardware validation remain pending. No Camera.UI integration or video transport changes in this commit.
