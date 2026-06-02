from __future__ import annotations

from typing import Any

import aiohttp


class ScryvexApiClient:
    def __init__(self, session: aiohttp.ClientSession, host: str, api_port: int) -> None:
        self._session = session
        self._base_url = f"http://{host}:{api_port}/api"

    async def get_status(self) -> dict[str, Any]:
        async with self._session.get(f"{self._base_url}/status") as response:
            response.raise_for_status()
            data = await response.json()
            return data if isinstance(data, dict) else {}

    async def get_cameras(self) -> list[dict[str, Any]]:
        async with self._session.get(f"{self._base_url}/cameras") as response:
            response.raise_for_status()
            data = await response.json()
            return data if isinstance(data, list) else []
