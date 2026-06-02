# Migration Notes

The reference camera implementation lives on the Pi 5, but this repository must remain Scryvex-only.
OmniCore can be used as a one-time source of camera data during migration, but it must not be required by the Home Assistant add-on after import.

## Source Components To Extract

- Scryvex camera manager
  - go2rtc registration logic
  - Ring token wrapping/unwrapping
  - Google/Nest source generation
  - ONVIF source handling
  - Wyze bridge/RTSP source handling
  - VicoHome exec/static source handling
  - camera add/delete/restore/toggle AI behavior

- Scryvex scanner
  - network scan behavior
  - Ring sync behavior

- `go2rtc.yaml`
  - proven stream patterns only
  - no live credentials

- `scryvex-yolo.py`
  - motion detection loop
  - database motion state updates

## Do Not Copy

- Non-camera smart-home runtimes, automations, bridges, dashboards, or device-control integrations.
- Runtime databases.
- `.env` files.
- Experimental provider research without a proven Scryvex stream path.

## Home Assistant Target

Scryvex should create Home Assistant camera and motion entities through the HACS integration.
The final add-on should run from its own `/data/scryvex.db`, provider credentials stored in its own camera records, and no OmniCore process or database mounted at runtime.
