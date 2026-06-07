from __future__ import annotations

import json
from typing import Any

import aiohttp
import voluptuous as vol

from homeassistant import config_entries
from homeassistant.helpers import config_validation as cv
from homeassistant.helpers.aiohttp_client import async_get_clientsession

from .api import ScryvexApiClient
from .const import (
    CAMERA_TYPES,
    CONF_API_PORT,
    CONF_GO2RTC_HTTP_PORT,
    CONF_GO2RTC_RTSP_PORT,
    CONF_HOST,
    DEFAULT_API_PORT,
    DEFAULT_GO2RTC_HTTP_PORT,
    DEFAULT_GO2RTC_RTSP_PORT,
    DEFAULT_HOST,
    DOMAIN,
)


def _parse_auth_data(raw: str) -> dict[str, Any] | str | None:
    raw = (raw or "").strip()
    if not raw:
        return None
    try:
        parsed = json.loads(raw)
    except json.JSONDecodeError:
        return raw
    return parsed if isinstance(parsed, dict) else raw


class ScryvexConfigFlow(config_entries.ConfigFlow, domain=DOMAIN):
    VERSION = 1

    @staticmethod
    def async_get_options_flow(config_entry: config_entries.ConfigEntry) -> config_entries.OptionsFlow:
        return ScryvexOptionsFlow(config_entry)

    async def async_step_user(self, user_input: dict[str, Any] | None = None):
        errors: dict[str, str] = {}

        if user_input is not None:
            client = ScryvexApiClient(
                async_get_clientsession(self.hass),
                user_input[CONF_HOST],
                user_input[CONF_API_PORT],
            )
            try:
                await client.get_status()
            except (aiohttp.ClientError, TimeoutError):
                errors["base"] = "cannot_connect"
            else:
                await self.async_set_unique_id(f"{user_input[CONF_HOST]}:{user_input[CONF_API_PORT]}")
                self._abort_if_unique_id_configured()
                return self.async_create_entry(title="Scryvex", data=user_input)

        schema = vol.Schema(
            {
                vol.Required(CONF_HOST, default=DEFAULT_HOST): str,
                vol.Required(CONF_API_PORT, default=DEFAULT_API_PORT): int,
                vol.Required(CONF_GO2RTC_HTTP_PORT, default=DEFAULT_GO2RTC_HTTP_PORT): int,
                vol.Required(CONF_GO2RTC_RTSP_PORT, default=DEFAULT_GO2RTC_RTSP_PORT): int,
            }
        )
        return self.async_show_form(step_id="user", data_schema=schema, errors=errors)


class ScryvexOptionsFlow(config_entries.OptionsFlow):
    def __init__(self, config_entry: config_entries.ConfigEntry) -> None:
        self._config_entry = config_entry

    async def async_step_init(self, user_input: dict[str, Any] | None = None):
        errors: dict[str, str] = {}

        if user_input is not None:
            client = ScryvexApiClient(
                async_get_clientsession(self.hass),
                self._config_entry.data.get(CONF_HOST, DEFAULT_HOST),
                self._config_entry.data.get(CONF_API_PORT, DEFAULT_API_PORT),
            )
            try:
                await client.add_camera(
                    user_input["name"],
                    user_input["url"],
                    user_input.get("type", "rtsp"),
                    user_input.get("has_auth", False),
                    _parse_auth_data(user_input.get("auth_data", "")),
                )
            except (aiohttp.ClientError, TimeoutError):
                errors["base"] = "cannot_connect"
            else:
                await self.hass.config_entries.async_reload(self._config_entry.entry_id)
                return self.async_create_entry(title="", data={})

        schema = vol.Schema(
            {
                vol.Required("name"): cv.string,
                vol.Required("url"): cv.string,
                vol.Optional("type", default="rtsp"): vol.In(CAMERA_TYPES),
                vol.Optional("has_auth", default=False): cv.boolean,
                vol.Optional("auth_data", default=""): cv.string,
            }
        )
        return self.async_show_form(step_id="init", data_schema=schema, errors=errors)
