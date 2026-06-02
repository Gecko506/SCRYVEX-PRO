# Scryvex Add-on

Runs Scryvex as an autonomous Home Assistant add-on.

Included:

- Scryvex API and web UI on port `1994`
- go2rtc HTTP/WebRTC on `1984`
- go2rtc RTSP on `8554`
- SQLite persistence in the add-on data directory

Not included:

- Non-camera smart-home runtimes or bridges
- Experimental provider research without a proven Scryvex stream path
- credentials, camera databases, or Pi runtime backups

Use the Scryvex HACS integration to expose cameras as native Home Assistant camera and motion entities.
