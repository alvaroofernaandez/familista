# Panel metrics: usage events and an admin API for sumi-panel

Goal: familista is deployed by sumi-panel (preprod and prod) and the owner
sees a familista dashboard in the panel: users, families, every app event,
most and least used features, performance and disk use. Familista records
the data and exposes it read-only; the panel collects it and draws it.

## Decisions

| ID | Decision | Status |
|---|---|---|
| P1 | Deploy is sumi-panel's: it pulls `ghcr.io/alvaroofernaandez/familista:sha-<7>` / `:latest` (already pushed by `.github/workflows/ci.yml` on main, with the `org.opencontainers.image.revision` label). Prod `https://familista.alvarofernandez.dev` (Cloudflare Access off), preprod `https://familista-preprod.alvarofernandez.dev` (Access on, no backup). Secrets in OpenBao `secret/projects/familista/<env>`, set by the owner | Agreed with panel 2026-12-02 |
| P2 | Pull model: the panel collector reads `GET /api/admin/resumen` every 60 s and `GET /api/admin/eventos?desde=<id>`; disk, image, CPU and memory come from Docker on the panel side | Agreed with panel |
| P3 | Admin API only on a second listener `ADMIN_ADDR` (e.g. `:9090`), published on loopback only, never through the tunnel. Bearer `METRICS_TOKEN` checked in constant time as well. `ADMIN_ADDR` empty = no admin listener; set without a token = refuse to boot | Proposed |
| P4 | Events come from one middleware, not from each feature: every non-GET `/api/` request and every 5xx becomes a row in `eventos` (`at`, `evento` = the ServeMux pattern such as `POST /api/familias`, status, ms, hashed account, hashed family). No feature package changes | Proposed |
| P5 | No PII: account and family ids are HMAC-SHA256 with a per-install random key kept in the DB, truncated to 12 hex chars. No emails, names, paths with values or bodies | Proposed |
| P6 | In-process request metrics per route pattern (count, errors, p50/p95/p99 from a fixed-bucket histogram), reset on restart; `rendimiento.desde` says when | Proposed |
| P7 | Retention: events older than 180 days are deleted once a day | Proposed |
| P8 | JSON contract is versioned (`"schema": 1`) and frozen in `docs/admin-api.md`; additive changes keep 1, breaking ones bump it | Proposed |

## Contract (schema 1)

`GET /api/admin/resumen`

```json
{
  "schema": 1,
  "generado": 1764700000,
  "revision": "8f44eb5…",
  "arranque": 1764690000,
  "app": "familista",
  "kpis": [
    {"id": "cuentas", "etiqueta": "Cuentas", "valor": 12, "grupo": "Totales"},
    {"id": "familias", "etiqueta": "Familias", "valor": 3, "grupo": "Totales"},
    {"id": "perfiles", "etiqueta": "Personas", "valor": 19, "grupo": "Totales"},
    {"id": "deseos", "etiqueta": "Deseos", "valor": 140, "grupo": "Totales"},
    {"id": "reservas", "etiqueta": "Reservas", "valor": 37, "grupo": "Totales"},
    {"id": "fotos", "etiqueta": "Fotos", "valor": 15, "grupo": "Totales"},
    {"id": "invitacionesPendientes", "etiqueta": "Invitaciones pendientes", "valor": 2, "grupo": "Totales"},
    {"id": "ocasiones_grupo", "etiqueta": "Navidad y grupo", "valor": 2, "grupo": "Ocasiones"},
    {"id": "ocasiones_cumple", "etiqueta": "Cumpleaños", "valor": 5, "grupo": "Ocasiones"},
    {"id": "ocasiones_amigo", "etiqueta": "Amigo invisible", "valor": 1, "grupo": "Ocasiones"},
    {"id": "activos_d1", "etiqueta": "Hoy", "valor": 4, "grupo": "Activos"},
    {"id": "activos_d7", "etiqueta": "7 días", "valor": 9, "grupo": "Activos"},
    {"id": "activos_d30", "etiqueta": "30 días", "valor": 11, "grupo": "Activos"}
  ],
  "series": {
    "dias": ["2026-11-03", "…", "2026-12-02"],
    "lineas": [
      {"id": "altas", "etiqueta": "Altas", "valores": [0, 1, "…"]},
      {"id": "activos", "etiqueta": "Cuentas activas", "valores": [2, 3, "…"]},
      {"id": "eventos", "etiqueta": "Eventos", "valores": [10, 31, "…"]},
      {"id": "familias", "etiqueta": "Familias nuevas", "valores": [0, 0, "…"]}
    ]
  },
  "uso": [
    {"evento": "POST /api/perfiles/{p}/deseos", "d30": 88, "total": 140, "ultimo": 1764699000}
  ],
  "rendimiento": {
    "desde": 1764690000, "peticiones": 5321, "errores5xx": 2,
    "rutas": [{"ruta": "GET /api/familias/{f}", "n": 900, "p50ms": 3, "p95ms": 12, "p99ms": 40, "errores": 0}]
  },
  "runtime": {"memoriaMB": 21.4, "goroutines": 14, "streamsAbiertos": 2},
  "db": {"bytes": 5242880, "walBytes": 32768, "tablas": {"cuentas": 12, "eventos": 4100}}
}
```

`uso` lists every pattern seen in the window, most used first (the least used are at the end; patterns never used are absent).
`kpis` is a flat list in display order. `series.dias` covers the last 30 days in UTC, oldest first, and every `valores` array has the same length as `dias`.

`GET /api/admin/eventos?desde=<id>&limite=<1..500, default 200>`

```json
{
  "schema": 1,
  "eventos": [
    {"id": 4101, "at": 1764699000, "evento": "POST /api/familias", "estado": 201, "ms": 8, "cuenta": "a1b2c3d4e5f6", "familia": ""}
  ],
  "siguiente": 4101
}
```

`desde` is exclusive; `siguiente` is the last id returned (equal to `desde` when there is nothing new).
Errors: 401 without or with a wrong token, 400 on a bad query.

## Tasks

- [x] PM-1 Migration 0015: `eventos` (id, at, evento, estado, ms, cuenta, familia; index on at) and the per-install HMAC key. RED first: the migration test.
- [x] PM-2 `internal/metricas`: the recording middleware (P4, P5) wrapped around the API mux, the in-process route histograms (P6) and the daily prune (P7). Tests: a POST becomes one event with hashed ids, a GET does not, a 5xx does, the hash never equals the raw id, percentiles from known samples.
- [ ] PM-3 Admin listener and API (P3, P8): `ADMIN_ADDR`, `METRICS_TOKEN` in config and `Validate`, `resumen` and `eventos` handlers, `docs/admin-api.md`, `.env.example`. Tests: 401 cases, constant-time compare, the cursor, the JSON shape against a golden sample, the admin routes absent from the public listener.
- [ ] PM-4 Verify: run locally with both listeners, curl both endpoints, send the sample to the panel session, `go vet ./...`, `go test -race ./...`, `make build`.
