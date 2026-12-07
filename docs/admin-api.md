# Admin API (schema 1)

Read-only metrics for the sumi-panel collector. The panel's side of the
contract is `sumi-panel/docs/app-metrics.md`; this file freezes ours. Additive
changes keep `"schema": 1`, breaking ones bump it.

## Enable it

| Variable | Meaning |
|---|---|
| `ADMIN_ADDR` | Listen address of the admin server, e.g. `:9090` in the container. Empty (default) = no admin listener |
| `METRICS_TOKEN` | Bearer secret, at least 32 characters (`openssl rand -hex 32`). Required whenever `ADMIN_ADDR` is set, in development too: the process refuses to boot without it or with a shorter one |

Add both to `.env.example` as commented lines:

```
# ADMIN_ADDR=127.0.0.1:9090
# METRICS_TOKEN=<openssl rand -hex 32>, at least 32 characters
```

The admin routes live **only** on that second `http.Server`. The public
listener answers 404 for `/api/admin/*` (covered by a test), so nothing is
reachable through the tunnel. Publish the admin port on loopback only:

```yaml
ports: ["127.0.0.1:${HOST_PORT}:8080", "127.0.0.1:${METRICS_PORT}:9090"]
```

The image sets the git revision through the `REVISION` build argument
(`docker build --build-arg REVISION=<sha>`), linked in with
`-ldflags -X .../internal/app.revision`. A plain `go build` falls back to the
`vcs.revision` of the build info, else `"unknown"`.

## Auth

`Authorization: Bearer <METRICS_TOKEN>` on every request, compared in constant
time (SHA-256 digests through `crypto/subtle`). Missing, malformed or wrong
token: `401` with `{"error":"unauthorized"}`. Only `GET` on the two routes
below; anything else is 404 (405 for another method on those paths) once
authenticated.

## `GET /api/admin/resumen`

```json
{
  "schema": 1,
  "generado": 1796212800,
  "app": "familista",
  "revision": "8f44eb5…",
  "arranque": 1796200000,
  "kpis": [
    {"id": "cuentas", "etiqueta": "Cuentas", "valor": 12, "grupo": "Totales"}
  ],
  "series": {
    "dias": ["2026-11-03", "…", "2026-12-02"],
    "lineas": [{"id": "altas", "etiqueta": "Altas", "valores": [0, 1, "…"]}]
  },
  "uso": [{"evento": "POST /api/familias", "d30": 88, "total": 140, "ultimo": 1796212740}],
  "rendimiento": {
    "desde": 1796200000, "peticiones": 5321, "errores5xx": 2,
    "rutas": [{"ruta": "GET /api/familias/{id}", "etiqueta": "Ver una familia", "n": 900, "p50ms": 3, "p95ms": 12, "p99ms": 40, "errores": 0}]
  },
  "runtime": {
    "memoriaMB": {"valor": 21.4, "etiqueta": "Memoria en uso (MB)"},
    "goroutines": {"valor": 14, "etiqueta": "Tareas en marcha"},
    "streamsAbiertos": {"valor": 2, "etiqueta": "Conexiones en directo abiertas"}
  },
  "db": {"bytes": 5242880, "walBytes": 32768, "tablas": {
    "cuentas": {"filas": 12, "etiqueta": "Cuentas"},
    "eventos": {"filas": 4100, "etiqueta": "Eventos registrados"}
  }}
}
```

Real responses: `admin-api.sample.resumen.json`, `admin-api.sample.eventos.json`.

- `generado`, `arranque`, `desde`, `ultimo`, `at`: Unix seconds. `arranque` is the process start.
- `kpis` is a flat list in display order. Ids and groups, in order:
  - Totales: `cuentas` (Cuentas), `familias` (Familias), `perfiles` (Personas),
    `deseos` (Deseos), `reservas` (Reservas), `fotos` (Fotos),
    `invitacionesPendientes` (Invitaciones pendientes: not revoked, not expired).
  - Ocasiones: `ocasiones_grupo` (Navidad y grupo), `ocasiones_cumple` (Cumpleaños),
    `ocasiones_amigo` (Amigo invisible).
  - Activos: `activos_d1` (Hoy, last 24 h), `activos_d7` (7 días), `activos_d30` (30 días):
    distinct hashed accounts that caused an event in the window. Reads are not
    events, so an account that only browsed is not counted.
- `series.dias` are the last 30 UTC days, oldest first. Every `valores` array
  has exactly `len(dias)` entries. Lines: `altas` (new accounts), `activos`
  (distinct active accounts that day), `eventos`, `familias` (new families).
- `uso` lists every pattern with at least one stored event (retention 180 days),
  ordered by `d30` descending, then `total`: the least used are last.
- `rendimiento` is in memory and resets on restart (`desde`). It covers every
  method and route pattern (`unmatched` for no match) except long-lived
  `text/event-stream` responses, whose duration would swamp the percentiles.
  Percentiles come from a fixed histogram (ms bounds 1, 2, 5, 10, 20, 50, 100,
  250, 500, 1000, 2500, 5000) and report the upper bound of the bucket that
  holds the sample; a slower sample reports 5000. `errores` counts 5xx.
- `runtime`: each entry is `{"valor": <number>, "etiqueta": "<Spanish label>"}`.
  `memoriaMB` is the Go heap in use, `streamsAbiertos` the open event streams
  (counted by the metrics middleware).
- `db.bytes` / `walBytes`: file sizes of `DATABASE_PATH` and `-wal`;
  `tablas` maps every table to `{"filas": <row count>, "etiqueta": "<Spanish label>"}`.
- `etiqueta` is optional everywhere it appears (still schema 1: a consumer that
  ignores it keeps working). It is plain Spanish for the person reading the
  panel. `rendimiento.rutas[].etiqueta` names what the person is doing ("Ver una
  familia") and is omitted for a route without a label; the panel humanises
  those. Labels never change a number.

## `GET /api/admin/eventos?desde=<id>&limite=<n>`

```json
{
  "schema": 1,
  "eventos": [
    {"id": 4101, "at": 1796212740, "evento": "POST /api/familias", "estado": 201, "ms": 8, "cuenta": "a1b2c3d4e5f6", "familia": ""}
  ],
  "siguiente": 4101
}
```

Oldest first (id ascending). `desde` is exclusive, default 0 (from the start).
`limite` is 1..500, default 200. `siguiente` is the last id returned, equal to
`desde` when nothing is new, so the collector can always store it back.
`400` with `{"error": …}` on a bad `desde` or `limite`.

## What is recorded, and the privacy rules

One middleware around the route mux records every non-GET/HEAD `/api/` request
and every 5xx. `evento` is the matched ServeMux pattern (`POST /api/familias/{id}/salir`),
never the URL with values. `cuenta` is the signed-in account and `familia` the
`{id}` of `/api/familias/{id}…` routes, each as the first 12 hex characters of
`HMAC-SHA256(key, "c:"|"f:" + id)`. The key is 32 random bytes generated per
install in the database (`metricas_clave`), so hashes cannot be reversed or
linked across installs. No emails, names, bodies or query strings are stored.
Hashes are stable, so two events of one account share a `cuenta`.

Events go through a bounded in-memory queue (1024) to one writer goroutine, so
a request never waits for the database; when the queue is full the event is
dropped and counted. The queue is flushed on shutdown. Events older than 180
days are deleted once a day.
