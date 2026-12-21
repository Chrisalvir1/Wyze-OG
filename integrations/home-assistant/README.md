# Wyze OG Speaker for Home Assistant

This integration uses the existing Wyze-OG Talk transport. It does not create a new
Camera.UI camera, RTSP source or HomeKit accessory.

Configure the speaker settings in Wyze-OG using the existing camera's native ID,
a private bind address and TCP port, a random bearer token of at least 32
characters, and the paths to a TLS certificate and private key on the Mac mini.
Home Assistant must trust the certificate for the configured endpoint hostname.
The speaker endpoint is disabled until these settings are provided.

Install the `wyze_og` directory in Home Assistant's `custom_components` directory.
The Home Assistant runtime must be able to run `ffmpeg`. The integration uses it
to decode TTS audio into PCM mono at 16 kHz. Add the platform configuration below
and load it in Home Assistant.

```yaml
media_player:
  - platform: wyze_og
    unique_id: wyze_og_living_room_speaker
    endpoint: https://wyze-speaker.example.internal:9443/play
    token: !secret wyze_og_speaker_token
```

Select the speaker in the `tts.speak` action. The endpoint accepts up to 30
seconds of decoded audio. `media_player.media_stop` cancels the playback
request and closes the camera speaker session. Talk and TTS share the same
speaker and allow only one session at a time.
