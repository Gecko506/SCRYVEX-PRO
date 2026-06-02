from __future__ import annotations

from datetime import timedelta
import logging
from typing import Any

from homeassistant.config_entries import ConfigEntry
from homeassistant.core import HomeAssistant
from homeassistant.helpers.aiohttp_client import async_get_clientsession
from homeassistant.helpers.update_coordinator import DataUpdateCoordinator

from .api import ScryvexApiClient
from .const import CONF_API_PORT, CONF_HOST, DEFAULT_API_PORT, DEFAULT_HOST, DOMAIN

_LOGGER = logging.getLogger(__name__)


class ScryvexCoordinator(DataUpdateCoordinator[dict[str, Any]]):
    def __init__(self, hass: HomeAssistant, entry: ConfigEntry) -> None:
        self.entry = entry
        self.host = entry.data.get(CONF_HOST, DEFAULT_HOST)
        self.api_port = entry.data.get(CONF_API_PORT, DEFAULT_API_PORT)
        self.client = ScryvexApiClient(async_get_clientsession(hass), self.host, self.api_port)
        super().__init__(
            hass,
            logger=_LOGGER,
            name=DOMAIN,
            update_interval=timedelta(seconds=20),
        )

    async def _async_update_data(self) -> dict[str, Any]:
        return {
            "status": await self.client.get_status(),
            "cameras": await self.client.get_cameras(),
        }
