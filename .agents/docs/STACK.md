# Stack Comparison & Recommendation — XORCIST

> Fokus: **Lua Encrypter/Decoder SaaS** = obfuscation engine (CPU-heavy, butuh perf & keamanan)
> + SaaS layer (auth, RBAC 3 role, billing multi-tier/subscription, admin, reseller, queue).
> Kriteria penilaian: **Engine fit**, **SaaS/CRUD speed**, **Billing & subscription**, **Perf**,
> **Ekosistem**, **Deploy/ops**, **Keamanan**, **Kurva belajar (solo dev)**.

---

## A. Kandidat Language / Stack per Lapisan

### 1. Obfuscation Engine (bagian paling teknis)
Butuh: parse Lua, manipulasi AST/bytecode, enkripsi string, control-flow, sandbox ketat, cepat.

| Opsi | Fit | Catatan |
|---|---|---|
| **Rust** (liblua/mlua, atau Lua VM sendiri) | ★★★★★ | Memory-safe, cepat, aman buat processing untrusted input. Terbaik buat custom VM. Build besar. |
| **C / C++** (liblua asli) | ★★★★★ | Referensi Lua asli. Perf top. Tapi rawan bug memori (RCE) — high risk. |
| **Go** (gopher-lua / cgo liblua) | ★★★★☆ | Cepat cukup, single binary, gampang deploy, GC aman. Ekosistem Lua lebih kecil. |
| **Lua** sendiri + `luac` | ★★★☆☆ | Natural buat bytecode Lua, tapi lemah buat struktur besar & sandbox. Bagus buat prototype. |
| **Node/TS** (fengari / WASM Lua) | ★★☆☆☆ | Lambat & gampang di-reverse. Jelek buat produk keamanan. |
| **Python** (lupa / lua bindings) | ★★☆☆☆ | GIL, lambat buat hot path. |

### 2. SaaS / Backend Layer
Butuh: auth, RBAC 3 role, subscription billing, invoice, admin panel, reseller, queue.

| Opsi | Fit | Catatan |
|---|---|---|
| **Laravel (PHP 8.3)** | ★★★★★ | Raja SaaS: Cashier/billing, Spatie permission (role), Filament admin (instan), Horizon queue, request validation, komunitas besar & familiar di ID. |
| **Node + NestJS (TS)** | ★★★★☆ | Structured, TS end-to-end. Billing/RBAC harus dirakit manual. Satu bahasa dgn FE. |
| **Go (Fiber/Gin/Echo)** | ★★★☆☆ | Cepat, single binary. Tapi billing/admin/reseller = rakit sendiri, lebih lama. |
| **Rust (Axum/Actix)** | ★★☆☆☆ | Perf top, tapi dev speed SaaS lambat. Overkill buat CRUD. |
| **Python (Django)** | ★★★★☆ | Django admin = admin panel instan, ORM mantap. Tapi GIL + harus pisah engine. |
| **C#/.NET (ASP.NET)** | ★★★★☆ | Mature, bagus, tapi ekosistem SaaS-billing ID lebih kecil dari Laravel. |

### 3. Frontend / Dashboard
| Opsi | Fit | Catatan |
|---|---|---|
| **Next.js (React/TS)** | ★★★★★ | Modern, SPA + SSR, gampang dipoles pakai Taste Skill. |
| **Laravel Livewire + Tailwind** | ★★★★☆ | Satu stack dgn backend Laravel, tanpa SPA terpisah. Cepat. |
| **Vue / Nuxt** | ★★★★☆ | Alternatif solid. |
| **SvelteKit** | ★★★★☆ | Ringan & cepat. |

### 4. Database / Infra
- **PostgreSQL** (default, relasional, JSONB buat features/meta) — rekomendasi utama.
- **Redis** (queue + cache + rate limit).
- **S3-compatible** (Cloudflare R2 / MinIO) buat file in/out script.

---

## B. Tabel Skor Ringkas (Stack Utuh)

Skala 1–5, bobot sesuai prioritas produk ini.

| Stack | Engine | SaaS/CRUD | Billing | Perf | Ekosistem | Ops/Deploy | Learning (solo) | **Total** |
|---|---|---|---|---|---|---|---|---|
| **Laravel + Rust engine** | 5 | 5 | 5 | 5 | 4 | 4 | 3 | **31 / 35** ⭐ |
| **Laravel + Go engine** | 4 | 5 | 5 | 4 | 4 | 5 | 4 | **31 / 35** ⭐ |
| Next.js + NestJS + Rust engine | 5 | 4 | 3 | 5 | 5 | 3 | 3 | 28 |
| Django + Rust/Go engine | 4 | 3 | 3 | 4 | 4 | 4 | 4 | 26 |
| Go (semua: API + engine) | 4 | 3 | 2 | 5 | 3 | 5 | 3 | 25 |
| Rust (semua: Axum + engine) | 5 | 2 | 2 | 5 | 3 | 3 | 2 | 22 |
| Node full-stack (Next API + engine) | 2 | 4 | 3 | 3 | 5 | 4 | 5 | 26 |
| PHP murni + C engine | 5 | 3 | 3 | 5 | 3 | 3 | 2 | 24 |

---

## C. Rekomendasi Final

### ⭐ PIlihan utama: **Laravel 11 (PHP 8.3) + Rust engine microservice**

**Kenapa Laravel buat SaaS layer:**
- **Spatie laravel-permission** → role `user / reseller / admin` + permission granular: beres dalam jam, bukan minggu.
- **Laravel Cashier** (Stripe) / **Paddle** / **Xendit-Midtrans** package → subscription, trial 3/7 hari,
  paket 10/20/35/365 hari, invoice, webhook, auto-expire: semua sudah ada pola jadi.
- **Filament v3** → panel **admin** dan **reseller** jadi dalam hitungan hari (CRUD, tabel, filter, chart).
- **Horizon** (queue) → dispatch job ke engine, retry, monitoring.
- **Reseller** = cukup: role reseller + tabel `credit_ledger` + generate `license_keys`. Bukan hal baru.
- Hosting murah (VPS biasa), komunitas Indonesia besar, dokumentasi tebal.

**Kenapa Rust buat engine:**
- Processing script **untrusted** dari user → memory-safety Rust = tidak ada buffer-overflow/RCE.
  Ini krusial karena engine tidak boleh ngeksekusi script user, dan Rust meminimalkan celah di parser.
- **Cepat** untuk control-flow flattening + custom VM (bagian terberat).
- Bisa jadi **binary microservice** terpisah, dipanggil via queue/HTTP internal → sandbox gampang
  (container no-network).

> Engine dipisah total dari SaaS layer = **isolasi keamanan** + scale horizontal + bisa ganti/ganti
> tanpa ganggu web.

### Alternatif kalau mau **lebih cepat & 1 bahasa ops**: **Laravel + Go engine (gopher-lua)**
Hampir sama kuat; Go lebih gampang deploy (single binary) dan belajar. Pakai ini kalau Rust terlalu
berat di awal. Perf sedikit di bawah Rust tapi cukup.

### Kalau mau **satu ekosistem TS**: **Next.js + NestJS + Rust/Go engine**
Enak kalau lu paling nyaman di TS. Tapi billing/RBAC/admin dirakit manual → lebih lama sampai rilis.

### Yang **tidak gua sarankan** buat core engine: Node/TS/Python/WASM-Lua
Terlalu lambat & gampang di-reverse untuk produk keamanan obfuscation. Boleh buat UI/tools ringan, bukan engine.

---

## D. Stack Final yang gua usulkan (konkret & versi)

| Lapisan | Teknologi |
|---|---|
| Frontend (dashboard) | **Next.js 15 (React + TS + Tailwind)** — dipoles pakai Taste Skill |
| API / SaaS layer | **Laravel 11 (PHP 8.3)** |
| Engine | **Rust** (axum/hyper microservice, mlua/liblua) — atau **Go** (gopher-lua) alternatif |
| Queue | **Redis** + Horizon (Laravel) / Redis Streams |
| DB | **PostgreSQL 16** |
| Object storage | **Cloudflare R2** (S3 API) / MinIO lokal |
| Auth web | Laravel session + Sanctum; API pakai Sanctum tokens |
| Billing | **Paddle / Stripe** (global) atau **Midtrans/Xendit** (IDR lokal) |
| Deploy | API: VPS Docker · Engine: container terpisah (no-network) · DB/Redis managed |
| Monitoring | Sentry + Grafana/Prometheus |

**Kenapa FE terpisah (Next.js) walau BE Laravel?** Karena dashboard encoder + taste-skill gampang
dipoles di React. Kalau mau simpel, pakai **Livewire** dan nikah langsung ke Laravel (1 repo).

---

## E. Struktur Repo Usulan

```
xorcist/
├─ apps/
│  ├─ web/            # Next.js dashboard (user/reseller/admin UI)
│  └─ api/            # Laravel 11 (auth, billing, RBAC, queue, admin API)
├─ engine/            # Rust obfuscation microservice (+ Go alt)
│  ├─ src/
│  ├─ Cargo.toml
│  └─ docker/
├─ packages/
│  └─ shared/         # tipe/contract API (opsional)
├─ docker-compose.yml # postgres, redis, minio, api, engine, web
└─ docs/
   ├─ PLANNING.md
   └─ STACK.md
```

---

## F. Toolchain minimum engine (checklist)

- **Lua 5.1 / 5.3 / Luau** parser (target Roblox=Luau, FiveM/standar=Lua 5.x).
- `luac` buat compile bytecode + strip debug.
- Encryptor: AES-GCM / ChaCha20 / XOR-cascade buat string & payload.
- VM: custom opcode dispatcher (Rust match/JIT-less, table-driven).
- Sandbox container: no-network, non-root, seccomp, read-only.

---

## G. Keputusan yang perlu Mahi konfirmasi

1. **Engine: Rust atau Go?** (Rust = max proteksi; Go = lebih cepat rilis)
2. **Frontend: Next.js terpisah atau Livewire nyatu Laravel?**
3. **Gateway: Paddle/Stripe (global, USD) atau Midtrans/Xendit (IDR)?**
4. **Target awal: Roblox (Luau), FiveM, atau Lua standar 5.1/5.3?** → nentuin parser & test.
5. **Trial: 3 hari, 7 hari, atau dua-duanya?**
6. **Custom VM di fase 1 atau nanti?**
7. **Deploy: VPS sendiri atau cloud?**
