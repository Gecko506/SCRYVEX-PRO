from __future__ import annotations

import json
from typing import Any

import voluptuous as vol

from homeassistant.config_entries import ConfigEntry
from homeassistant.core import HomeAssistant, ServiceCall, SupportsResponse
from homeassistant.helpers import config_validation as cv

from .const import (
    BUILD_NUMBER,
    CAMERA_TYPES,
    DOMAIN,
    INTEGRATION_VERSION,
    PLATFORMS,
    SERVICE_ADD_CAMERA,
    SERVICE_DELETE_CAMERA,
    SERVICE_RESTORE_CAMERA,
    SERVICE_TOGGLE_AI,
)
from .coordinator import ScryvexCoordinator


ADD_CAMERA_SCHEMA = vol.Schema(
    {
        vol.Required("name"): cv.string,
        vol.Required("url"): cv.string,
        vol.Optional("type", default="generic"): vol.In(CAMERA_TYPES),
        vol.Optional("has_auth", default=False): cv.boolean,
        vol.Optional("auth_data", default=""): cv.string,
    }
)

CAMERA_ID_SCHEMA = vol.Schema({vol.Required("camera_id"): cv.positive_int})


async def async_setup_entry(hass: HomeAssistant, entry: ConfigEntry) -> bool:
    coordinator = ScryvexCoordinator(hass, entry)
    await coordinator.async_config_entry_first_refresh()
    hass.data.setdefault(DOMAIN, {})[entry.entry_id] = coordinator
    await hass.config_entries.async_forward_entry_setups(entry, PLATFORMS)
    _async_register_services(hass, entry)
    return True


async def async_unload_entry(hass: HomeAssistant, entry: ConfigEntry) -> bool:
    unload_ok = await hass.config_entries.async_unload_platforms(entry, PLATFORMS)
    if unload_ok:
        hass.data[DOMAIN].pop(entry.entry_id, None)
    return unload_ok


def _coordinator(hass: HomeAssistant, entry_id: str) -> ScryvexCoordinator:
    return hass.data[DOMAIN][entry_id]


def _parse_auth_data(raw: str) -> dict[str, Any] | str | None:
    raw = (raw or "").strip()
    if not raw:
        return None
    try:
        parsed = json.loads(raw)
    except json.JSONDecodeError:
        return raw
    return parsed if isinstance(parsed, dict) else raw


def _async_register_services(hass: HomeAssistant, entry: ConfigEntry) -> None:
    if hass.services.has_service(DOMAIN, SERVICE_ADD_CAMERA):
        return

    async def _reload() -> None:
        await hass.config_entries.async_reload(entry.entry_id)

    async def add_camera(call: ServiceCall) -> dict[str, Any]:
        coord = _coordinator(hass, entry.entry_id)
        camera = await coord.client.add_camera(
            call.data["name"],
            call.data["url"],
            call.data.get("type", "generic"),
            call.data.get("has_auth", False),
            _parse_auth_data(call.data.get("auth_data", "")),
        )
        await coord.async_request_refresh()
        await _reload()
        return {"camera": camera}

    async def delete_camera(call: ServiceCall) -> dict[str, Any]:
        coord = _coordinator(hass, entry.entry_id)
        result = await coord.client.delete_camera(call.data["camera_id"])
        await coord.async_request_refresh()
        await _reload()
        return result

    async def restore_camera(call: ServiceCall) -> dict[str, Any]:
        coord = _coordinator(hass, entry.entry_id)
        camera = await coord.client.restore_camera(call.data["camera_id"])
        await coord.async_request_refresh()
        await _reload()
        return {"camera": camera}

    async def toggle_ai(call: ServiceCall) -> dict[str, Any]:
        coord = _coordinator(hass, entry.entry_id)
        camera = await coord.client.toggle_ai(call.data["camera_id"])
        await coord.async_request_refresh()
        return {"camera": camera}

    async def diagnostics(call: ServiceCall) -> dict[str, Any]:
        coord = _coordinator(hass, entry.entry_id)
        return {
            "version": INTEGRATION_VERSION,
            "build": BUILD_NUMBER,
            "cameras": len((coord.data or {}).get("cameras", [])),
        }

    hass.services.async_register(
        DOMAIN,
        SERVICE_ADD_CAMERA,
        add_camera,
        schema=ADD_CAMERA_SCHEMA,
        supports_response=SupportsResponse.ONLY,
    )
    hass.services.async_register(
        DOMAIN,
        SERVICE_DELETE_CAMERA,
        delete_camera,
        schema=CAMERA_ID_SCHEMA,
        supports_response=SupportsResponse.ONLY,
    )
    hass.services.async_register(
        DOMAIN,
        SERVICE_RESTORE_CAMERA,
        restore_camera,
        schema=CAMERA_ID_SCHEMA,
        supports_response=SupportsResponse.ONLY,
    )
    hass.services.async_register(
        DOMAIN,
        SERVICE_TOGGLE_AI,
        toggle_ai,
        schema=CAMERA_ID_SCHEMA,
        supports_response=SupportsResponse.ONLY,
    )
    hass.services.async_register(
        DOMAIN,
        "diagnostics",
        diagnostics,
        supports_response=SupportsResponse.ONLY,
    )
