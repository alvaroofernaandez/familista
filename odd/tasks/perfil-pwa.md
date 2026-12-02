# Profiles, family cover, per-screen decorations, PWA

Goal: a family can have a cover photo; each person edits a profile with a photo and
gift-useful details; every screen has its own decoration; the app installs as a PWA and
asks to be installed on phones from the first visit.

## Decisions

| ID | Decision | Status |
|---|---|---|
| P1 | Photos are BLOBs in SQLite (`fotos` table), resized in the browser to WebP before upload: avatar 512x512, cover 1600x600, server cap 400 KB, content sniffed (`image/webp`, `image/jpeg`, `image/png` only), served from `/api/fotos/{id}` with a hash-versioned URL and `Cache-Control: immutable` | Decided 2026-12-02 (owner: "en el sqlite") |
| P2 | Family cover: only admins set or remove it; members see it on the family screen and `/inicio` cards. No cover = current look | Decided 2026-12-02 |
| P3 | Profile ("Mi perfil", `/perfil`): photo, name, short phrase, birthday (day and month, optional year), sizes (clothes, shoes), "Me encanta" and "Mejor no me regales" lists, avatar colour. Own profile and managed profiles are editable by their account; family members read it from the carta and personas screens. Avatars show the photo or the initial on the chosen colour everywhere | Decided 2026-12-02 (owner: "foto de perfil y cosas guays") |
| P4 | Decorations: new hand-drawn Go wallpapers for `familia`, `perfil`, `sugerencias` and `ocasiones` (light, dark, hc; mobile and desktop) in `brand/tools/cmd/wallpapers`; each screen uses its own | Decided 2026-12-02 |
| P5 | PWA: service worker caches the app shell and static assets (network first for `/api`, never caches API responses with personal data); manifest gets `id`, `scope`, screenshots and shortcuts. Install banner shows on phones from the first visit until installed (hidden in `display-mode: standalone`); Android/Chromium uses `beforeinstallprompt`, iOS shows "Compartir → Añadir a pantalla de inicio" steps. Closing it hides it for the session only | Decided 2026-12-02 (owner: "aviso persistente") |

## Tasks

- [x] P-1 Backend, RED first: migration `0011` (`fotos`, `familias.portada_id`, `perfiles` profile columns), upload/serve/delete photo endpoints with size, type and permission checks, profile read/update, family cover set/remove; account deletion removes photos.
- [ ] P-2 Profile screen `/perfil` (and `?perfil=` for managed ones): edit form, client-side resize, avatar component used in topbar, personas, carta and inicio; family view of a profile.
- [ ] P-3 Family cover: upload/crop on the family screen for admins, cover on family screen and `/inicio` cards.
- [x] P-4 Wallpapers P4: generator scenes, files in `web/static/wallpapers`, `Wallpaper` type and pages wired.
- [x] P-5 PWA P5: service worker, manifest, install banner (Android + iOS), offline fallback.
- [ ] P-6 Verify: screenshots 375 and 1280, light and dark; `make test`, `make build`; Lighthouse-style installability check in Chromium.
