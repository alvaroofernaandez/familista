# 01 · Foundations

Familista is a free web app where a family shares *cartas* (wishlists) for the Three Kings and other occasions, and where gifts can be reserved without the person who owns the list ever finding out.

## Purpose

Make gift-giving inside a family easy, fair and a surprise. Everyone writes what they would love, everyone else can quietly claim a gift so nobody doubles up, and the list holder never sees who reserved what.

## Values

| Value | What it means in the product |
|---|---|
| Calidez | We talk like someone in the family, never like a service. |
| Sorpresa protegida | Reservation privacy is the product. We never hint, leak or "accidentally" show it. |
| Sencillez | One clear thing per screen. A grandparent can use it without help. |
| Hecho a mano | Slightly imperfect, tender, a child's letter. Never slick or corporate. |
| Gratis y honesto | Free, no dark patterns, no guilt-trip copy. |

## Personality

| It is | It is not |
|---|---|
| Warm, close, tender | Cold, institutional, "enterprise" |
| Plain and clear | Technical, jargon-heavy, clever for its own sake |
| Playful in small doses (a wink, a Kings reference) | Childish, loud, emoji-spammy |
| Calm when something goes wrong | Alarmist, blaming, robotic |
| Respectful of every age | Condescending, over-explaining |
| Handcrafted: paper, ink, wax seal | Glassy, gradient-heavy, "AI-looking" |

## Voice and tone

The voice is constant (warm, plain, Spanish from Spain, "tú"). The tone shifts with the situation. Rule of thumb: say what happened, say what to do next, in as few words as a person would use.

| Situation | Tone | Pattern | Example |
|---|---|---|---|
| Onboarding | Welcoming, brief, one step at a time | Invite, do not instruct | "Empecemos por tu carta. ¿Qué te haría ilusión?" |
| Empty state | Encouraging, light humour allowed | Say what goes here + one action | "Aquí aparecerán tus deseos. Añade el primero." |
| Error | Calm, never blaming, never technical | What went wrong in human terms + what you can do | "No hemos podido guardar el deseo. Inténtalo de nuevo en un momento." |
| Success | Short, warm, specific | Confirm the thing, no fanfare | "Deseo guardado." |
| Reservation (reserver) | Complicit, discreet | Confirm + reassure about secrecy | "Reservado. Nadie de la carta lo sabrá, solo tú." |
| Reservation (list holder) | Silent | Never mention reservations, counts, or who | (The holder's screens show no reservation state at all.) |
| Reminder | Friendly nudge, never pressure | Date in words + one useful action | "Faltan 10 días para los Reyes. Quizá quieras mirar las cartas." |
| Email | Like a short note from a relative | Subject says the point, one button, sign-off | Subject: "Marta te ha invitado a la familia Ruiz" |

Never: guilt ("¡No te quedes sin regalo!"), urgency tricks, blame ("Has introducido mal..."), or jokes about failure when someone lost data.

## Spanish microcopy rules

- **Tú, always.** Never "usted", never "vosotros" for a single person. Plural address to a group uses "vosotros" only in family-wide emails ("Ya podéis ver la carta").
- **Sentence case.** "Añadir deseo", not "Añadir Deseo". Proper nouns keep capitals (Reyes Magos, Navidad).
- **No exclamation spam.** At most one `!` in a whole screen, only for real delight (first wish saved). Always paired with `¡` opening. Never in errors.
- **No emoji in UI.** A single emoji is allowed in emails' subject only if the coordinator approves it; default is none.
- **Verb-first buttons**, 1-3 words: "Guardar deseo", "Invitar", "Reservar".
- **Numbers and dates, es-ES.** Decimal comma (`9,00 €`); thousands separator only from five digits, as `Intl.NumberFormat('es-ES')` does (`1234,50 €`, `12.345,50 €`); currency after the number with a non-breaking space (`12,50 €`). Dates in words: "6 de enero de 2027"; short form `06/01/2027` only in dense tables. Relative: "hace 2 días", "dentro de 10 días". 24 h clock: "18:30". Ordinals avoided.
- **Plain length.** Titles up to 6 words, buttons up to 3, error messages up to 2 short sentences.
- **Inclusive wording without symbols.** Use collective nouns ("la familia", "las personas de la carta"), never `@`, `x`, `e` or slashes ("niños/as").
- **One term per concept** (glossary below). Never rotate synonyms for variety.
- **Punctuation.** `¿ ?` and `¡ !` always paired. Ellipsis character `…`, not three dots. Quotes: «guillemets» for quoted names only when needed.

## Glossary

The exact Spanish term to use, and the synonyms that are forbidden in UI, emails and docs.

| Concept | Use | Forbidden synonyms |
|---|---|---|
| A person's wishlist | **carta** (e.g. "la carta de Lucía") | lista, wishlist, lista de deseos, perfil de regalos |
| One item on a carta | **deseo** | producto, artículo, ítem, elemento, regalo (a *deseo* becomes a *regalo* only once someone gives it) |
| Claim a gift quietly | **reservar** / "reservado" | comprar, apartar, bloquear, apuntarse, coger, marcar como comprado |
| A date a carta is for | **ocasión** (Reyes Magos, cumpleaños, Navidad) | evento, fecha, campaña, temporada |
| The group | **familia** | grupo, equipo, comunidad, espacio, organización |
| A person with an account | **miembro** / "persona de la familia" | usuario, cuenta, perfil, participante |
| Person without own login, managed by an adult | **perfil gestionado** only in settings and admin text; elsewhere "[Nombre] (lo gestionas tú)" | menor, subcuenta, cuenta hija, usuario dependiente |
| Admin of a familia | **administrador** / **administradora** | owner, propietario, moderador, jefe |
| Invite someone | **invitación**, "invitar" | link de acceso, enlace de registro, código de unión |
| Invite link | "enlace de invitación" | URL, link, token, código |
| Idea offered by a member | **sugerencia** | recomendación, propuesta, feedback |
| Sign in / up | **entrar** / **crear cuenta** | login, loguearse, registrarse, autenticarse |
| Link to a store page | **enlace** | URL, link, hipervínculo |
| The holder (owner of the carta) | "quien tiene la carta" / "la persona de la carta" in internal docs; in UI simply "tú" | owner, dueño, titular |
| Three Kings | **Reyes Magos**, "los Reyes" | Santa, Papá Noel (unless the ocasión says so), Epifanía |
| Delete | **quitar** (from a carta) / **eliminar** (account, familia) | borrar, destruir, remove |

## D8 · Nothing technical, ever

No person using Familista should ever read something an engineer would. Everything below is **forbidden in UI strings, emails, toasts, page titles, alt text, aria labels and notification previews**. A copy test (T5/T9) scans strings against this list; if a string matches, the build fails.

### Forbidden

- Identifiers: ids, UUIDs, slugs shown as text, database keys, hashes.
- Error codes and statuses: `500`, `404`, `ERR_*`, `P2002`, "código de error".
- Stack traces, exception names, file paths, line numbers.
- Raw URLs as labels (show a human name or the domain's meaning: "Ver en la tienda").
- Jargon: token, null, undefined, NaN, servidor, base de datos, API, JSON, request, endpoint, cache, timeout, backend, query, payload, webhook, cookie, parámetro, excepción, sesión expirada, debug, log.
- Raw timestamps (`2026-12-02T10:31:00Z`), enum values (`PENDING`, `is_reserved`), field names (`wish_id`).
- Blaming the user ("entrada no válida", "has introducido mal").

### Human rewrites (before and after)

| # | Technical (never) | Human (use) |
|---|---|---|
| 1 | Error 500: Internal Server Error | Algo no ha ido bien por nuestra parte. Inténtalo de nuevo en un momento. |
| 2 | 404 Not Found | No encontramos esta página. Quizá el enlace esté incompleto. |
| 3 | 403 Forbidden | Esta carta es solo para su familia. Pide que te inviten. |
| 4 | 401 Unauthorized | Necesitas entrar para ver esto. |
| 5 | Sesión expirada | Hace un rato que no te veíamos. Vuelve a entrar para seguir. |
| 6 | Network request failed | Parece que no hay conexión. Cuando vuelva, lo intentamos de nuevo. |
| 7 | Failed to fetch wishes: undefined | No hemos podido cargar los deseos. Prueba a recargar la página. |
| 8 | Invalid token | Este enlace ya no funciona. Pide a quien te invitó que te mande otro. |
| 9 | Invitation token expired | La invitación ha caducado. Pide una nueva a la familia. |
| 10 | Validation error: name must not be null | Pon un nombre para continuar. |
| 11 | Unique constraint failed on (email) | Ya existe una cuenta con este correo. ¿Quieres entrar? |
| 12 | Database connection error | No podemos guardar nada ahora mismo. Tus cambios siguen aquí; vuelve a intentarlo en un rato. |
| 13 | Rate limit exceeded (429) | Vas muy rápido para nosotros. Espera un minuto y sigue. |
| 14 | Wish id 3f2a-... not found | Este deseo ya no está en la carta. Puede que alguien lo haya quitado. |
| 15 | Internal error: TypeError: cannot read properties of undefined | Algo ha fallado al abrir esto. Ya estamos en ello; prueba de nuevo en un momento. |
| 16 | Request timeout | Está tardando más de lo normal. ¿Lo intentamos otra vez? |
| 17 | Invalid input | Revisa el correo: parece que falta algo. |
| 18 | https://www.tienda.es/p/8837?ref=abc as a link label | Ver en la tienda |
| 19 | Reservation status: RESERVED | Reservado (solo lo ve quien reserva y el resto de la familia, nunca quien tiene la carta) |
| 20 | Upload failed: file too large (max 5242880 bytes) | La foto pesa demasiado. Prueba con una más pequeña (máximo 5 MB). |
| 21 | Magic link expired | El enlace de entrada ha caducado. Te enviamos otro al correo. |
| 22 | Email delivery failed (SMTP 550) | No hemos podido enviar el correo. Revisa que la dirección esté bien escrita. |
| 23 | Concurrent modification detected | Alguien ha cambiado esto a la vez que tú. Recargamos para que veas lo último. |
| 24 | Deleted 1 row | Deseo quitado de la carta. |

### Reservation privacy in copy

Any string shown to the holder of a carta must not contain: "reservado", "reservar", "alguien ha reservado", counts of reservations, or any hint that a reservation exists. Reservation copy is for other members only.
