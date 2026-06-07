DOMAIN = "scryvex"
INTEGRATION_VERSION = "0.2.0"
BUILD_NUMBER = "20260607.1"

CONF_HOST = "host"
CONF_API_PORT = "api_port"
CONF_GO2RTC_RTSP_PORT = "go2rtc_rtsp_port"
CONF_GO2RTC_HTTP_PORT = "go2rtc_http_port"

DEFAULT_HOST = "127.0.0.1"
DEFAULT_API_PORT = 1994
DEFAULT_GO2RTC_RTSP_PORT = 8554
DEFAULT_GO2RTC_HTTP_PORT = 1984

PLATFORMS = ["camera", "binary_sensor"]

CAMERA_TYPES = ["generic", "rtsp", "onvif", "ring", "wyze", "tapo", "vicohome", "google", "tuya"]

SERVICE_ADD_CAMERA = "add_camera"
SERVICE_DELETE_CAMERA = "delete_camera"
SERVICE_RESTORE_CAMERA = "restore_camera"
SERVICE_TOGGLE_AI = "toggle_ai"
