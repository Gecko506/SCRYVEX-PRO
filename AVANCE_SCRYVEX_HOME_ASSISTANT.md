# Avance Scryvex Home Assistant

Fecha de avance: 2026-06-01

## Objetivo

Convertir el repositorio Scryvex en un sistema autonomo para Home Assistant:

- Add-on de Home Assistant para ejecutar Scryvex, go2rtc, UI web y base SQLite propia.
- Integracion HACS para exponer camaras y sensores de movimiento en Home Assistant.
- Mantener solo el sistema de camaras Scryvex.
- Quitar dependencias runtime de OmniCore, HomeKit, Matter y otros sistemas ajenos.

## Estado General

El proyecto ya tiene una primera base funcional de add-on + HACS.

Scryvex ahora puede compilar como imagen de add-on, levantar API/UI, registrar streams en go2rtc y guardar camaras en su propia base SQLite. OmniCore no es dependencia runtime; solo existe un importador opcional para migrar camaras existentes desde una DB Omni durante la transicion.

## Estructura Creada

- `addons/scryvex/`
  - `config.yaml`: manifiesto del add-on.
  - `Dockerfile`: build multi-stage para backend Go, UI React y runtime Home Assistant.
  - `run.sh`: arranca go2rtc y Scryvex.
  - `go2rtc.yaml.example`: configuracion base autonoma de go2rtc.
  - `README.md`: descripcion del add-on.

- `custom_components/scryvex/`
  - Integracion HACS con config flow.
  - Entidades `camera`.
  - Entidades `binary_sensor` para movimiento.
  - Cliente API y coordinator para consultar Scryvex.

- Archivos raiz:
  - `repository.json`: repo de add-ons Home Assistant.
  - `hacs.json`: metadatos HACS.
  - `README.md`: arquitectura y alcance.
  - `MIGRATION.md`: limites de migracion.
  - `AVANCE_SCRYVEX_HOME_ASSISTANT.md`: este documento.

## Backend Scryvex

Cambios principales:

- Version marcada como `2.1.0-ha`.
- Base de datos cambiada a SQLite.
- Ruta de DB configurable por `SCRYVEX_DB_PATH`.
- UI servida desde `SCRYVEX_UI_DIST`.
- Proxy interno `/go2rtc/*` hacia go2rtc.
- API bajo `/api`.

Endpoints principales:

- `GET /api/status`
- `GET /api/system`
- `GET /api/cameras`
- `GET /api/cameras/deleted`
- `GET /api/cameras/providers`
- `POST /api/cameras`
- `DELETE /api/cameras/{id}`
- `POST /api/cameras/{id}/restore`
- `POST /api/cameras/{id}/toggle_ai`
- `GET /api/go2rtc`
- `POST /api/cameras/import/omni`

## Tipos de Camara Soportados

La base ya soporta normalizacion y armado de fuentes go2rtc para:

- `rtsp`: RTSP directo con credenciales opcionales.
- `http`: HTTP/MJPEG directo con credenciales opcionales.
- `onvif`: fuente `onvif://` para go2rtc.
- `ring`: fuente `ring:` con `device_id` y `refresh_token` empaquetado.
- `nest`: fuente `nest:` con SDM `project_id`, `device_id`, `client_id`, `client_secret` y `refresh_token`.
- `wyze`: entrada por RTSP o por Wyze Bridge externo.
- `vicohome`: entrada por fuente `exec:` o fuente estatica compatible con go2rtc.

Notas:

- Wyze no incluye todavia un bridge Wyze embebido dentro del add-on; acepta stream RTSP/bridge.
- VicoHome no incluye todavia el script final embebido; acepta fuente `exec:`/estatica para migrar el patron existente.
- Ring y Nest tienen source builders, pero falta validacion real con cuentas vivas dentro de Home Assistant.
- ONVIF usa fuente go2rtc; el discovery ONVIF automatico completo queda pendiente.

## Seguridad

Se agrego redaccion de secretos en respuestas API:

- URLs con usuario/password se devuelven como `redacted:redacted`.
- Query params sensibles como `refresh_token`, `client_secret`, `password` y `token` se devuelven redactados.
- Las credenciales se conservan en la DB propia de Scryvex para poder registrar streams, pero no deben mostrarse en UI/API.

Importante:

- La DB Omni se puede montar solo lectura para importar camaras existentes.
- Despues de importar, Scryvex usa su propia DB y OmniCore puede eliminarse.
- No copiar `.env`, backups, DBs runtime ni credenciales al repositorio.

## UI Web

Cambios en `ui/src/App.tsx`:

- API relativa `/api` para funcionar dentro del add-on.
- Stream iframe usando `/go2rtc/stream.html`.
- Selector de proveedor al agregar camara.
- Campos especificos para RTSP, HTTP, ONVIF, Ring, Google Nest, Wyze Bridge y VicoHome.
- Redaccion visual de URLs con credenciales.
- Tabla de camaras muestra tipo de camara.
- Papelera de camaras eliminadas se mantiene.

## HACS

La integracion HACS:

- Se conecta al API local de Scryvex.
- Crea entidades `camera`.
- Crea sensores de movimiento.
- Usa go2rtc RTSP para `stream_source`.
- Usa go2rtc HTTP para snapshots.

Pendiente:

- Mejorar adicion dinamica de nuevas camaras sin reload si Home Assistant no refresca entidades automaticamente.
- Probar flujo completo en Home Assistant real.

## Verificaciones Realizadas

Pasaron:

- Compilacion Python HACS:
  - `python3 -m py_compile custom_components/scryvex/*.py`

- Tests Go:
  - `go test ./...`

- Build UI:
  - `npm ci && npm run build` dentro de Docker `node:22-bookworm`

- Build Docker del add-on en `amd64`:
  - `docker build --platform linux/amd64 --build-arg BUILD_FROM=ghcr.io/home-assistant/amd64-base-debian:bookworm -f addons/scryvex/Dockerfile -t scryvex-addon-test .`

- Prueba de arranque local del contenedor:
  - `GET /api/status` respondio `{"status":"ok","version":"2.1.0-ha"}`.

- Prueba de importacion desde DB Omni:
  - Se monto la DB Omni solo lectura.
  - El endpoint `/api/cameras/import/omni` pudo importar camaras existentes.
  - Se detecto y corrigio una filtracion inicial de URL con credenciales en la respuesta.

Verificacion de redaccion:

- Se repitio una importacion local desde DB Omni montada solo lectura.
- La camara se importo correctamente.
- El API ya no devolvio usuario/password reales en la URL.

Pendiente al cierre de este avance:

- Guardar copia final en `/Users/gecko/Desktop/SCRYVEX ORIGINAL`.

## Limites Actuales

No esta listo como produccion final hasta validar en la Raspberry Pi 5 / Home Assistant real:

- Instalacion del add-on desde repo.
- Instalacion HACS.
- Registro real de camaras en go2rtc.
- Entidades `camera.*` visibles en Home Assistant.
- Stream WebRTC/RTSP por proveedor.
- Ring/Nest con credenciales reales.
- ONVIF discovery automatico.
- Wyze Bridge real o embebido.
- Script final de VicoHome.
- YOLO/motion loop completo.

## Proximos Pasos Recomendados

1. Rebuild final despues de la correccion de redaccion.
2. Probar importacion Omni una vez mas sin exponer secretos.
3. Instalar add-on en Home Assistant de la Raspberry Pi 5.
4. Probar primero RTSP/ONVIF.
5. Probar Ring.
6. Probar Google Nest.
7. Definir si Wyze Bridge se embebe en el add-on o se deja como dependencia externa configurada.
8. Migrar/embutir VicoHome stream script.
9. Migrar YOLO y grabacion.
10. Cuando todo este validado, eliminar cualquier uso de DB Omni y dejar solo Scryvex autonomo.
