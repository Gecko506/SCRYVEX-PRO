from __future__ import annotations

from urllib.parse import quote

from homeassistant.components.camera import Camera
from homeassistant.config_entries import ConfigEntry
from homeassistant.core import HomeAssistant
from homeassistant.helpers.aiohttp_client import async_get_clientsession
from homeassistant.helpers.entity import DeviceInfo
from homeassistant.helpers.update_coordinator import CoordinatorEntity

from .const import (
    CONF_GO2RTC_HTTP_PORT,
    CONF_GO2RTC_RTSP_PORT,
    CONF_HOST,
    DEFAULT_GO2RTC_HTTP_PORT,
    DEFAULT_GO2RTC_RTSP_PORT,
    DEFAULT_HOST,
    DOMAIN,
)


async def async_setup_entry(hass: HomeAssistant, entry: ConfigEntry, async_add_entities) -> None:
    coordinator = hass.data[DOMAIN][entry.entry_id]
    async_add_entities(ScryvexCamera(coordinator, entry, camera) for camera in coordinator.data["cameras"])


class ScryvexCamera(CoordinatorEntity, Camera):
    _attr_has_entity_name = True

    def __init__(self, coordinator, entry: ConfigEntry, camera: dict) -> None:
        super().__init__(coordinator)
        Camera.__init__(self)
        self._entry = entry
        self._camera = camera
        camera_id = camera.get("id")
        name = camera.get("name") or f"Camera {camera_id}"
        self._attr_unique_id = f"scryvex_camera_{camera_id}"
        self._attr_name = name
        self._attr_device_info = DeviceInfo(
            identifiers={(DOMAIN, str(camera_id))},
            name=name,
            manufacturer="Scryvex",
            model=camera.get("type") or "camera",
        )

    @property
    def camera(self) -> dict:
        for camera in self.coordinator.data.get("cameras", []):
            if camera.get("id") == self._camera.get("id"):
                return camera
        return self._camera

    @property
    def is_on(self) -> bool:
        return bool(self.camera.get("enabled", True))

    async def stream_source(self) -> str:
        host = self._entry.data.get(CONF_HOST, DEFAULT_HOST)
        port = self._entry.data.get(CONF_GO2RTC_RTSP_PORT, DEFAULT_GO2RTC_RTSP_PORT)
        return f"rtsp://{host}:{port}/{quote(self.camera.get('name', ''))}"

    async def async_camera_image(self, width: int | None = None, height: int | None = None) -> bytes | None:
        host = self._entry.data.get(CONF_HOST, DEFAULT_HOST)
        port = self._entry.data.get(CONF_GO2RTC_HTTP_PORT, DEFAULT_GO2RTC_HTTP_PORT)
        src = quote(self.camera.get("name", ""))
        url = f"http://{host}:{port}/api/frame.jpeg?src={src}"
        session = async_get_clientsession(self.coordinator.hass)
        async with session.get(url) as response:
            if response.status != 200:
                return None
            return await response.read()
