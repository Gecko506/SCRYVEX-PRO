from __future__ import annotations

from homeassistant.components.binary_sensor import BinarySensorDeviceClass, BinarySensorEntity
from homeassistant.config_entries import ConfigEntry
from homeassistant.core import HomeAssistant
from homeassistant.helpers.entity import DeviceInfo
from homeassistant.helpers.update_coordinator import CoordinatorEntity

from .const import DOMAIN


async def async_setup_entry(hass: HomeAssistant, entry: ConfigEntry, async_add_entities) -> None:
    coordinator = hass.data[DOMAIN][entry.entry_id]
    async_add_entities(ScryvexMotionSensor(coordinator, camera) for camera in coordinator.data["cameras"])


class ScryvexMotionSensor(CoordinatorEntity, BinarySensorEntity):
    _attr_device_class = BinarySensorDeviceClass.MOTION
    _attr_has_entity_name = True

    def __init__(self, coordinator, camera: dict) -> None:
        super().__init__(coordinator)
        self._camera_id = camera.get("id")
        name = camera.get("name") or f"Camera {self._camera_id}"
        self._attr_unique_id = f"scryvex_motion_{self._camera_id}"
        self._attr_name = "Motion"
        self._attr_device_info = DeviceInfo(
            identifiers={(DOMAIN, str(self._camera_id))},
            name=name,
            manufacturer="Scryvex",
            model=camera.get("type") or "camera",
        )

    @property
    def is_on(self) -> bool:
        for camera in self.coordinator.data.get("cameras", []):
            if camera.get("id") == self._camera_id:
                return bool(camera.get("motion_detected", False))
        return False
