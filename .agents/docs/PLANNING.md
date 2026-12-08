# XORCIST — Lua Encrypter / Decoder SaaS
### Product & Technical Planning (v1 draft)

> Dokumen ini rencana produk + teknis sebelum coding. Stack dipilih di `docs/STACK.md`.

---

## 1. Ringkasan Produk

**XORCIST** = layanan web untuk **melindungi (encrypt/obfuscate) script Lua** jadi output yang aman
dijalankan, sekaligus **runtime decoder** yang membongkar payload saat script jalan. Cocok buat
developer game (Roblox, FiveM, Unity+Lua, custom engine), modder, dan penjual script yang mau
kode mereka nggak gampang dicuri / dibaca ulang.

**Value utama:**
- Proteksi berlapis (string encryption, control-flow, VM, anti-tamper, anti-debug).
- **License lock**: output bisa diiket ke HWID / masa aktif / key → nyambung ke model subscription.
- Dashboard lengkap: encoder playground, riwayat, API key, admin, reseller.
- Tier jelas: trial gratis → paket harian → tahunan.

**User utama / segmen:**
- Script seller (jual script Lua, butuh anti-crack).
- Game server owner (ngunci script ke server/HWID).
- Dev yang mau enkripsi asset/config Lua.
- Reseller: jual ulang key/credit ke klien mereka.

---

## 2. Peran & Hak Akses (Roles)

| Role | Akses inti |
|---|---|
| **user** | Encode/decode script sesuai kuota paket, lihat riwayat, manage API key, beli/upgrade paket |
| **reseller** | Semua hak user + panel reseller: saldo/credit, harga wholesale, generate key buat klien, sub-account, komisi, statistik |
| **admin** | Full: manage user/reseller, paket & harga, order/invoice, engine config, layer default, audit log, refund, impersonate (log) |

Hierarki: `user < reseller < admin`. Reseller punya `reseller_id` (parent) buat tracking komisi.
Pakai **RBAC** (role + permission granular), bukan cuma flag.

---

## 3. Paket & Tier (Pricing Model)

Model: **subscription berbasis durasi** + kuota (jumlah encryption / hari) + limit fitur.

| Tier | Durasi | Target | Fitur (contoh) |
|---|---|---|---|
| **Free Trial** | 3 hari **atau** 7 hari (pilih salah satu business rule) | Coba-coba | Layer dasar, kuota kecil (mis. 10 encrypt/hari), watermark wajib, no API, no license-lock |
| **Starter** | 10 hari | User baru | Semua layer dasar + string enc + bytecode, kuota 50/hari, API basic |
| **Pro** | 20 hari | Seller aktif | Semua layer kecuali VM, license-lock (HWID+expiry), anti-tamper, kuota 200/hari |
| **Elite** | 35 hari | Power user / toko | Semua layer **+ Custom VM**, priority queue, no-log, kuota 500/hari |
| **Annual** | 1 tahun (365 hari) | Komitmen | Semua fitur Elite, kuota tertinggi, harga per-hari paling murah |

Aturan bisnis:
- Trial = **1x per akun** (cek email + device fingerprint), expire → downgrade ke `none`.
- Durasi paket = hari kalender; expired → API key revoke, output baru diblok, riwayat tetap.
- **Reseller** beli **credit** (bukan subscription pribadi): credit dipotong tiap encode, atau
  reseller buat **key** paket (10/20/35/365 hari) buat klien dengan harga wholesale.
- Semua harga & fitur disimpan di tabel `plans` (bisa diubah admin tanpa deploy).

> Catatan: harga final + mata uang (IDR/USD) di-set admin di panel; kode pakai `plans` tabel.

---

## 4. Fitur Inti

### 4.1 Encoder (Obfuscation Layers)
Setiap layer **toggleable** + punya **strength level** (low/med/high) yang ngaruh ke perf output.

1. **String Encryption** — string literal dienkripsi (XOR/AES/RC4/custom stream), decrypt runtime.
2. **Number/Constant Encoding** — angka dipecah / arithmetic-split.
3. **Bytecode Compilation** — compile via `luac`, strip debug info (line/var names).
4. **Control Flow Flattening** — `if/while/for` → state-machine dispatcher.
5. **Opaque Predicates** — cabang palsu always/never-true.
6. **Dead Code Injection** — junk code unreachable.
7. **Local Renaming** — nama variabel lokal jadi meaningless.
8. **Global Access Obfuscation** — indirection via `_ENV` / `getfenv`.
9. **String Splitting** — string dipecah + concat runtime.
10. **Function Wrapping / Inlining** — split/merge fungsi.
11. **Minification** — strip whitespace/komentar (paling ringan, default on).
12. **Anti-Tamper** — checksum bytecode, tolak kalau dimodif.
13. **Anti-Debug / Anti-Hook** — deteksi `debug.sethook`, `debug.getinfo`, hook check.
14. **Watermark** — embed user/order ID (invisible, buat tracing kebocoran).
15. **Custom VM** (premium) — Lua bytecode → opcode VM custom.
16. **License Lock** (premium) — HWID / expiry / key, terikat subscription.
17. **Runtime Loader ("Decoder")** — bootstrap yang decode + load payload saat jalan.

Output = single `.lua` (atau `.luac` binary + loader), plus metadata (layer dipakai, size, perf).

### 4.2 Decoder
- **Runtime decoder**: bagian bootstrap di output (decode-on-run). Ini "decoder" yang dikirim ke klien.
- **Owner/Admin decode tool**: dengan key asli, owner bisa buka/inspect script yang dia protect
  (buat support/debug). Bukan public deobfuscator.
- (Opsional fase 2): **Analyzer** — tampilkan kemungkinan fungsi/string dari script tanpa menjalankannya.

> PENTING: engine **TIDAK PERNAH mengeksekusi** script user. Hanya parse/transform sebagai teks/bytecode.
> Menjalankan Lua user = RCE. Semua worker jalan di container tanpa network.

### 4.3 Dashboard User
- Encoder playground (paste/upload → pilih layer → run → download).
- Riwayat job (status, layer, size, waktu, download ulang).
- API key management (generate/revoke, scope).
- Langganan & invoice.
- License manager (kalau pakai license-lock).

### 4.4 Panel Reseller
- Saldo credit + top-up.
- Generate key paket (10/20/35/365 hari) dengan harga wholesale.
- Sub-account buat klien.
- Statistik penjualan + komisi.
- API reseller (buat automasi jual).

### 4.5 Panel Admin
- CRUD user/reseller, ubah role, suspend.
- CRUD paket & harga & fitur.
- Order/invoice/refund.
- Engine config (layer default, kuota, rate limit).
- Audit log (siapa ngapain).
- Statistik platform.

---

## 5. Data Model (inti)

```
users            (id, name, email, password, role[user|reseller|admin], reseller_id?, status, created_at)
roles / permissions (RBAC granular)
plans            (id, slug, name, duration_days, price, currency, features JSON, encrypt_limit_per_day, layer_presets, api_access, vmlock bool)
subscriptions    (id, user_id, plan_id, is_trial, starts_at, ends_at, status, auto_renew, gateway, gateway_ref)
trials           (user_id, used_at, fingerprint)     -- 1x per akun/device
orders           (id, user_id, plan_id, amount, status, invoice_no)
payments         (id, order_id, gateway, gateway_txn, status, paid_at)
reseller_profiles (user_id, credit_balance, commission_rate, wholesale_discount, api_key)
credit_ledger    (id, reseller_id, delta, reason, ref, created_at)
license_keys     (id, reseller_id|user_id, plan_id, key, used_by?, used_at, expires_at)
api_keys         (id, user_id, key_hash, scope, last_used, revoked_at)
encrypt_jobs     (id, user_id, input_ref, layers JSON, status, engine, output_ref, size_in, size_out, perf_ms, created_at)
script_history   (id, job_id, orig_name, sha_in, sha_out, watermark, created_at)
licenses         (id, job_id, user_id, hwid, expires_at, status)   -- script-level lock
audit_logs       (id, actor_id, action, target, meta JSON, ip, created_at)
settings         (key, value JSON)   -- global config
```

Storage file: **S3-compatible** (Cloudflare R2 / MinIO). DB: **PostgreSQL**. Cache/queue: **Redis**.

---

## 6. Arsitektur Sistem

```
        ┌───────────────┐      HTTPS/JSON      ┌─────────────────────┐
        │  Web Frontend │ ───────────────────▶ │   API (SaaS layer)  │
        │ (dashboard)   │ ◀─────────────────── │ auth·billing·roles  │
        └───────────────┘                      └───────┬─────────────┘
                                                       │ enqueue
                                              ┌────────▼─────────┐
                                              │  Redis Queue      │
                                              └────────┬─────────┘
                                                       │ job
                                     ┌─────────────────▼──────────────────┐
                                     │  Obfuscation Engine (worker)       │
                                     │  containerized · no network · CPU  │
                                     │  parse → transform → output        │
                                     └─────────────────┬──────────────────┘
                                                       │ result → S3
                              ┌───────────────┬────────▼────────┐
                              │ PostgreSQL    │  Object Storage  │
                              │ (state)       │  (R2 / MinIO)    │
                              └───────────────┴──────────────────┘
```

**Flow encode:**
1. User submit (code + pilihan layer) → API cek auth + kuota + plan fitur.
2. Simpan input ke storage, buat `encrypt_job(status=queued)`.
3. Enqueue ke Redis → worker engine ambil.
4. Engine obfuscate (murni transform, no exec), simpan output ke storage.
5. Update status `done`; frontend polling / WebSocket / notif.
6. User download; kuota dipotong; audit log.

**Flow billing:** gateway (Paddle/Stripe/Midtrans) → webhook → update `payments`/`subscriptions`.

**Skala:** engine worker scale horizontal (CPU-bound). API stateless di belakang load balancer.

---

## 7. Keamanan (WAJIB)

- **Engine sandbox**: container tanpa network, read-only FS kecuali /tmp, non-root, seccomp. Script user
  cuma dibaca sebagai data — **tidak pernah dieksekusi**.
- **Kuota & rate limit** per user/API key (Redis).
- **2FA** buat admin + reseller.
- **Enkripsi at-rest** (DB + storage), **HTTPS only**.
- Password hash Argon2/bcrypt; API key disimpan sebagai hash.
- **CSRF** (web) + **JWT/session** (API), sanitasi semua input.
- Audit log immutable buat aksi admin/reseller.
- Anti-abuse trial: fingerprint + email verify + IP heuristics.

---

## 8. Roadmap Build (fase)

| Fase | Isi | Deliverable |
|---|---|---|
| **0** | Setup repo, stack, DB schema, auth + RBAC | Login, role user/reseller/admin jalan |
| **1** | Engine v1: minify + string enc + bytecode + watermark + runtime loader | Encode sederhana end-to-end |
| **2** | API + queue + job + history + dashboard encoder | Encode via UI, history, download |
| **3** | Billing: plans, trial 3/7d, paket 10/20/35/365, gateway, invoice | Bisa subscribe & expire otomatis |
| **4** | Panel admin (Filament/backoffice) | Admin manage semua |
| **5** | Panel reseller + credit + key generation + komisi | Reseller jual key |
| **6** | Engine lanjut: control-flow, anti-debug, anti-tamper, license-lock | Paket Pro/Elite works |
| **7** | Custom VM (premium) + API public + docs | Elite + developer API |
| **8** | Hardening, perf, monitoring, launch | Production |

---

## 9. Yang perlu Mahi putuskan nanti

- Mata uang & harga tiap tier (IDR/USD) + gateway (Midtrans/Xendit lokal vs Paddle/Stripe global).
- Trial: **3 hari atau 7 hari** (atau dua-duanya beda kuota).
- Custom VM: perlu di fase 1 atau nanti (berat).
- Target awal: Roblox / FiveM / Unity-Lua (nentuin contoh & test case).
