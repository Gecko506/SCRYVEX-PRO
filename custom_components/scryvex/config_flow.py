from __future__ import annotations

from typing import Any

import aiohttp
import voluptuous as vol

from homeassistant import config_entries
from homeassistant.helpers.aiohttp_client import async_get_clientsession

from .api import ScryvexApiClient
from .const import (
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


class ScryvexConfigFlow(config_entries.ConfigFlow, domain=DOMAIN):
    VERSION = 1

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
