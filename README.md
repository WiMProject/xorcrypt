# XoRCrypt

Lua code protection as a service. A Go engine rewrites a Lua chunk through seventeen
transform layers and wraps it in an encrypted loader; the app around it handles accounts,
plans, license keys, resellers, API tokens, and job history.

Built on [Laravel for Go](https://laravel.com/go/docs) with Inertia + React + TypeScript.

## Run it

```sh
go run . serve --port 8123      # app
npm run dev:vite                # frontend dev server (proxied at APP_URL)
```

Then open `http://127.0.0.1:8123` (or whatever `APP_URL` points at).

Database is Postgres, configured in `.env` as `DB_DSN`. Migrations run on boot.

```sh
laravel migrate        # or: go run . migrate
```

## Demo accounts

Seeded by `go run . demo` (also runs from `commands/demo.go`'s registration):

| Role     | Email                      | Password   | Plan             |
| -------- | -------------------------- | ---------- | ---------------- |
| user     | `user@xorcrypt.test`       | `password` | trial-7          |
| reseller | `reseller@xorcrypt.test`   | `password` | pro-20, 250 cr   |
| admin    | `admin@xorcrypt.test`      | `password` | unlimited        |

All three carry the WhatsApp number `6287819471008`.

## The engine

`engine/` is self-contained and framework-free — it takes Lua source, a profile, and
options, and returns a protected chunk plus stats (bytes in, bytes out, layer count,
checksum). Nothing in it touches the database.

Profiles clamp what runs:

- `light` — cheap passes, small output, fastest to build
- `standard` — the full seventeen layers
- `max` — standard plus the heavier passes and tighter key handling

Every run reseeds from a fresh random source, so the same input never produces the same
output twice. The output targets Lua 5.1 and runs unmodified on Luau.

Optional per-job bindings: watermark string, a license key the loader checks at runtime,
an expiry unix time, and a seed for reproducible builds.

```sh
go test ./engine
```

## Layout

```
engine/                 transform layers, loader emitter, profiles
handlers/               HTTP handlers, grouped per resource
  auth/                 register, login, logout, me
  encode/               protect a script, job index/show/destroy
  keys/                 license keys and API tokens
  reseller/             credit balance, key generation, ledger
  admin/                accounts, plans, grants
  plans/  trials/  usage/  profile/  pages/
models/                 users, plans, subscriptions, keys, jobs, credits, tokens
services/               entitlements, maintenance, WhatsApp, hashing
commands/               xorcist:expire, xorcist:prune, xorcist:wa, demo
routes/                 web.go, api.go
resources/js/pages/     Inertia pages (Welcome, Dashboard, Encode, Keys, …)
resources/css/app.css   the whole design system
public/moments/         the vendored motion kit used by the landing page
```

## Access model

A user needs an active subscription window to protect code. The window comes from one of:

- a **trial** — `trial-3` or `trial-7`, one per account
- a **license key** — issued by a reseller or an admin, single use, opens the plan's window
- an **admin grant** — admins bypass every cap (`Access.Unlimited()`)

Admins always resolve to `max` with no byte cap. Everyone else is clamped to their plan's
profile and `max_bytes`.

Browser mutations post to web routes; JSON reads live under `/api/*` behind
`Authorization: Bearer <token>`, where the token belongs to an `api_keys` row.

## Maintenance

```sh
go run . xorcist:expire     # close subscriptions whose window ended
go run . xorcist:prune      # drop job output older than 30 days
go run . xorcist:wa         # flush queued WhatsApp notices
```

Scheduled in `bootstrap/app.go`. WhatsApp stays on the `log` provider until
`WA_PROVIDER` and a token (Fonnte/Wablas, or Meta `WA_PHONE_ID`) are set.

## Design

One theme across every page: paper ground `#f2f0ea`, ink `#101214`, a single accent
`#b8350a`, sharp 2/4/6 radii, Geist and Geist Mono. Code windows invert to a dark inset
panel so output reads as an artifact rather than prose.

The landing page runs one section per screen (`main > section { height: 100svh }`), the
hero alone on the first fold, with `--hm` raising the minimum on phones where the content
needs the room.

## Checks

```sh
go test ./...          # feature tests + engine
go vet ./...
npm run types:check
npm run build
```
