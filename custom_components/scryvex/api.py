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

    async def add_camera(
        self,
        name: str,
        url: str,
        camera_type: str = "generic",
        has_auth: bool = False,
        auth_data: dict[str, Any] | str | None = None,
    ) -> dict[str, Any]:
        payload = {
            "name": name,
            "url": url,
            "type": camera_type,
            "has_auth": has_auth,
            "auth_data": auth_data,
        }
        async with self._session.post(f"{self._base_url}/cameras", json=payload) as response:
            response.raise_for_status()
            data = await response.json()
            return data if isinstance(data, dict) else {}

    async def delete_camera(self, camera_id: int) -> dict[str, Any]:
        async with self._session.delete(f"{self._base_url}/cameras/{camera_id}") as response:
            response.raise_for_status()
            if response.status == 204:
                return {"ok": True}
            data = await response.json()
            return data if isinstance(data, dict) else {"ok": True}

    async def restore_camera(self, camera_id: int) -> dict[str, Any]:
        async with self._session.post(f"{self._base_url}/cameras/{camera_id}/restore") as response:
            response.raise_for_status()
            data = await response.json()
            return data if isinstance(data, dict) else {}

    async def toggle_ai(self, camera_id: int) -> dict[str, Any]:
        async with self._session.post(f"{self._base_url}/cameras/{camera_id}/toggle_ai") as response:
            response.raise_for_status()
            data = await response.json()
            return data if isinstance(data, dict) else {}
