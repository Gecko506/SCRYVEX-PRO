# Scryvex

Scryvex is an autonomous camera engine for Home Assistant.

It runs camera stream management in a Home Assistant add-on and exposes cameras back to Home Assistant through a HACS custom integration.
It is autonomous at runtime: the add-on stores its own SQLite database and does not require OmniCore after migration.

## Architecture

- Root directory (`config.yaml`, `Dockerfile`, etc.): Home Assistant add-on.
  - Runs the Scryvex API and web UI on port `1994`.
  - Runs go2rtc for RTSP/WebRTC camera restreaming.
  - Stores camera metadata in SQLite under the add-on data directory.

- `custom_components/scryvex`: HACS integration.
  - Connects to the Scryvex API.
  - Creates native Home Assistant `camera` entities.
  - Creates motion `binary_sensor` entities.

## What This Migration Intentionally Removes

- Non-camera smart-home runtimes and bridges.
- Systemd-only Raspberry Pi deployment assumptions.
- Pi runtime databases, secrets, backups, virtualenvs, node_modules, and local caches.

## Current Status

This branch starts the Home Assistant migration from the Pi 5 Scryvex camera work:

- backend converted from PostgreSQL to local SQLite
- go2rtc registration kept in the Scryvex backend
- provider source builders added for RTSP, HTTP/MJPEG, ONVIF, Ring, Google Nest, Wyze bridge streams, and VicoHome exec/static streams
- optional one-time Omni DB camera importer added for migration only
- add-on scaffold added
- HACS integration scaffold added
- unrelated smart-home bridge code excluded

Provider-specific camera work from the Pi 5 should be migrated into Scryvex incrementally and tested per provider.

## Omni Migration Boundary

OmniCore is not a runtime dependency. If `SCRYVEX_OMNI_DB_PATH` or `/api/cameras/import/omni` is used, it only imports existing Scryvex camera rows into the add-on database. After import, Scryvex owns the records and OmniCore can be removed.

## Provider Migration Queue

Known working or partially working pieces from the Pi 5 should be migrated in this order:

1. Generic RTSP/HTTP cameras.
2. ONVIF cameras through go2rtc `onvif://` sources.
3. Ring token handling.
4. Google/Nest go2rtc source generation.
5. VicoHome recovery behavior after power loss.
6. Wyze OG/V2 bridge behavior.
7. YOLO motion detection and recording hooks.
