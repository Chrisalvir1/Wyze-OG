"""Home Assistant media player for the Wyze-OG speaker."""
import asyncio

from aiohttp import Fingerprint

import voluptuous as vol

from homeassistant.components import media_source
from homeassistant.components.media_player import (
    PLATFORM_SCHEMA,
    MediaPlayerEntity,
    MediaPlayerEntityFeature,
    MediaPlayerState,
)
from homeassistant.components.media_player.browse_media import async_process_play_media_url
from homeassistant.exceptions import HomeAssistantError
from homeassistant.helpers import config_validation as cv
from homeassistant.helpers.aiohttp_client import async_get_clientsession

PLATFORM_SCHEMA = PLATFORM_SCHEMA.extend(
    {
        vol.Required("endpoint"): cv.url,
        vol.Required("token"): cv.string,
        vol.Required("unique_id"): cv.string,
        vol.Optional("certificate_sha256"): vol.Match(r"^[0-9a-fA-F]{64}$"),
    }
)


async def async_setup_platform(hass, config, async_add_entities, discovery_info=None):
    """Register the configured physical speaker."""
    endpoint = config["endpoint"]
    if not endpoint.startswith("https://"):
        raise HomeAssistantError("Wyze OG speaker endpoint requires HTTPS")
    fingerprint = config.get("certificate_sha256")
    tls = Fingerprint(bytes.fromhex(fingerprint)) if fingerprint else True
    async_add_entities([WyzeSpeaker(endpoint, config["token"], config["unique_id"], tls)])


class WyzeSpeaker(MediaPlayerEntity):
    """Send Home Assistant TTS audio through Wyze-OG Talk."""

    _attr_name = "Wyze OG Speaker"
    _attr_should_poll = False
    _attr_state = MediaPlayerState.IDLE
    _attr_supported_features = (
        MediaPlayerEntityFeature.PLAY_MEDIA | MediaPlayerEntityFeature.STOP
    )

    def __init__(self, endpoint, token, unique_id, tls):
        self._endpoint = endpoint
        self._tls = tls
        self._token = token
        self._attr_unique_id = unique_id
        self._job = None

    async def async_play_media(self, media_type, media_id, **kwargs):
        if not media_source.is_media_source_id(media_id):
            raise HomeAssistantError("Select an audio source from Home Assistant")
        await self.async_media_stop()
        self._job = self.hass.async_create_task(self._play(media_id))

    async def async_media_stop(self):
        job = self._job
        if job is not None:
            job.cancel()
            await asyncio.gather(job, return_exceptions=True)

    async def async_will_remove_from_hass(self):
        await self.async_media_stop()

    async def _play(self, media_id):
        self._attr_state = MediaPlayerState.PLAYING
        self.async_write_ha_state()
        try:
            async with asyncio.timeout(55):
                source = await media_source.async_resolve_media(
                    self.hass, media_id, self.entity_id
                )
                url = async_process_play_media_url(self.hass, source.url)
                client = async_get_clientsession(self.hass)
                data = bytearray()
                async with client.get(url) as response:
                    response.raise_for_status()
                    async for chunk in response.content.iter_chunked(65536):
                        data.extend(chunk)
                        if len(data) > 4 * 1024 * 1024:
                            raise HomeAssistantError("TTS audio exceeds 4 MiB")
                process = await asyncio.create_subprocess_exec(
                    "ffmpeg", "-nostdin", "-v", "error", "-protocol_whitelist", "pipe",
                    "-i", "pipe:0", "-vn", "-t", "30", "-ac", "1", "-ar", "16000",
                    "-f", "s16le", "pipe:1",
                    stdin=asyncio.subprocess.PIPE,
                    stdout=asyncio.subprocess.PIPE,
                    stderr=asyncio.subprocess.DEVNULL,
                )
                try:
                    pcm, _ = await process.communicate(data)
                finally:
                    if process.returncode is None:
                        process.kill()
                        await process.wait()
                if process.returncode or not pcm:
                    raise HomeAssistantError("Could not decode TTS audio")
                async with client.post(
                    self._endpoint, data=pcm, allow_redirects=False, ssl=self._tls,
                    headers={
                        "Authorization": "Bearer " + self._token,
                        "Content-Type": "application/octet-stream",
                    },
                ) as response:
                    if response.status != 204:
                        raise HomeAssistantError(
                            f"Wyze OG playback failed (HTTP {response.status})"
                        )
        finally:
            self._attr_state = MediaPlayerState.IDLE
            self._job = None
            self.async_write_ha_state()
