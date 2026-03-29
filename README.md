# Football Team Management API

REST API backend untuk manajemen tim sepak bola amatir perusahaan XYZ, dibangun menggunakan **Go + Gin + GORM + PostgreSQL**.

## Live Demo

| | URL |
|---|---|
| **Frontend** | https://test-ayo-frontend-production.up.railway.app/login |
| **API Base URL** | https://test-ayo-api-production.up.railway.app/api/v1 |
| **Swagger UI** | https://test-ayo-api-production.up.railway.app/swagger/index.html |

> API sudah di-deploy di Railway dan siap diakses. Untuk melihat integrasi API dengan frontend, buka **[https://test-ayo-frontend-production.up.railway.app/login](https://test-ayo-frontend-production.up.railway.app/login)**.
> Login menggunakan akun seeder: `admin@xyz.com` / `password123`.

## Fitur

- Manajemen tim sepak bola (CRUD)
- Manajemen pemain per tim dengan validasi nomor punggung unik
- Penjadwalan pertandingan antar tim
- Pelaporan hasil pertandingan beserta detail gol
- Laporan pertandingan lengkap (skor, status, top scorer, akumulasi kemenangan)
- **Pagination & search** pada semua endpoint list (max 50 data/halaman)
- **Seeder otomatis** — data awal langsung tersedia saat pertama kali app dijalankan
- Autentikasi admin menggunakan JWT
- Soft delete pada semua data
- Security headers & request size limiter
- **Rate limiting per IP** (10 req/s, burst 30)
- Unit test dengan coverage **84%+**
- **Dokumentasi interaktif via Swagger UI**

---

## Tech Stack

| Layer | Technology |
|---|---|
| Language | Go 1.23+ |
| Framework | Gin |
| ORM | GORM |
| Database | PostgreSQL 16 |
| Auth | JWT (HS256) + bcrypt |
| Containerization | Docker + Docker Compose |
| Testing | testify (assert + mock) |
| Linting | golangci-lint |
| Rate Limiting | golang.org/x/time/rate |

---

## Struktur Proyek

```
.
├── cmd/api/main.go               # Entry point
├── internal/
│   ├── config/config.go          # Konfigurasi via environment variables
│   ├── domain/
│   │   ├── entities/             # GORM model (Team, Player, Match, Goal, User)
│   │   └── repositories/         # Repository interfaces
│   ├── handlers/                 # HTTP request handlers
│   ├── middleware/               # Auth, CORS, security, logging
│   ├── models/                   # Request & response DTOs
│   ├── repositories/             # Implementasi GORM repository
│   ├── services/                 # Business logic
│   └── server/server.go          # DI wiring & router setup
├── pkg/database/
│   ├── database.go               # Koneksi DB + AutoMigrate
│   └── seeder.go                 # Data awal (teams, players, matches, admin)
├── docs/
│   ├── swagger/                  # Auto-generated Swagger docs (docs.go, swagger.json, swagger.yaml)
│   ├── Football_API.postman_collection.json
│   └── API_DOCUMENTATION.md
├── docker-compose.yml
├── Dockerfile
├── Makefile
├── .env.example
├── .golangci.yml             # golangci-lint config
└── coverage.html             # HTML coverage report (generated)
```

---

## Database Schema

```mermaid
erDiagram
    USER ||--o{ USERSESSION : has
    TEAM ||--o{ PLAYER : has
    TEAM ||--o{ MATCH : plays_home
    TEAM ||--o{ MATCH : plays_away
    MATCH ||--|| MATCHRESULT : has
    MATCH ||--o{ GOAL : contains
    PLAYER ||--o{ GOAL : scores

    USER {
        uint ID PK
        string Email
        string Name
        string PasswordHash
        datetime CreatedAt
        datetime UpdatedAt
        datetime DeletedAt
    }

    USERSESSION {
        uint ID PK
        uint UserID FK
        datetime ExpiresAt
        datetime CreatedAt
        datetime DeletedAt
    }

    TEAM {
        uint ID PK
        string Name
        string Logo
        int YearFounded
        string Address
        string City
        datetime CreatedAt
        datetime UpdatedAt
        datetime DeletedAt
    }

    PLAYER {
        uint ID PK
        uint TeamID FK
        string Name
        float Height
        float Weight
        string Position
        int JerseyNumber
        datetime CreatedAt
        datetime UpdatedAt
        datetime DeletedAt
    }

    MATCH {
        uint ID PK
        datetime MatchDate
        uint HomeTeamID FK
        uint AwayTeamID FK
        string Status
        datetime CreatedAt
        datetime UpdatedAt
        datetime DeletedAt
    }

    MATCHRESULT {
        uint ID PK
        uint MatchID FK, UK
        int HomeScore
        int AwayScore
        datetime CreatedAt
        datetime UpdatedAt
    }

    GOAL {
        uint ID PK
        uint MatchID FK
        uint PlayerID FK
        int Minute
        datetime CreatedAt
        datetime UpdatedAt
        datetime DeletedAt
    }
```

---

## Cara Menjalankan

### Prasyarat

- Go 1.21+
- Docker & Docker Compose

### 1. Clone & konfigurasi

```bash
cp .env.example .env
# Edit .env sesuai kebutuhan (terutama JWT_SECRET di production)
```

### 2. Jalankan dengan Docker Compose

```bash
# Start semua service (PostgreSQL + API)
make docker-up

# Lihat logs API
make docker-logs

# Stop
make docker-down
```

> **Seeder otomatis berjalan** saat pertama kali app start (jika database masih kosong).
> Data yang dibuat:
> - 1 akun admin (`admin@xyz.com` / `password123`)
> - 8 tim dengan 11 pemain masing-masing (88 pemain total)
> - 16 pertandingan (12 completed dengan hasil & gol, 4 scheduled)

### 3. Jalankan lokal (tanpa Docker)

```bash
# Pastikan PostgreSQL berjalan dan .env sudah dikonfigurasi
make run
```

### 4. Generate ulang Swagger docs

Perlu dijalankan setiap kali ada perubahan pada annotation handler:

```bash
make swagger
```

### 5. Build binary

```bash
make build
# Binary tersedia di bin/api
```

### 6. Jalankan unit test

```bash
make test
```

### 7. Coverage report

```bash
make coverage
# Output: total coverage % di terminal
# File:   coverage.html (buka di browser)
```

### 8. Linting

```bash
make lint
# Auto-install golangci-lint jika belum ada
```

---

## Swagger UI

**Production (online):**
```
https://test-ayo-api-production.up.railway.app/swagger/index.html
```

**Local:**
```
http://localhost:8080/swagger/index.html
```

> Swagger UI hanya aktif di mode `development`. Di production (`ENVIRONMENT=production`) route ini dinonaktifkan otomatis.

**Cara autentikasi di Swagger UI:**
1. Jalankan endpoint **Login** untuk mendapatkan token
2. Klik tombol **Authorize** (ikon gembok) di kanan atas halaman
3. Masukkan `Bearer <token>` lalu klik **Authorize**
4. Semua endpoint yang memerlukan auth kini bisa dieksekusi langsung dari UI

**Alternatif — Import ke Postman:**
- `docs/Football_API.postman_collection.json` — collection dengan semua endpoint + contoh request/response
- `docs/Football_API.postman_environment.json` — environment variable (base_url, token)

---

## Environment Variables

| Variable | Default | Keterangan |
|---|---|---|
| `SERVER_PORT` | `8080` | Port server |
| `ENVIRONMENT` | `development` | `development` / `production` |
| `READ_TIMEOUT` | `30s` | HTTP read timeout |
| `WRITE_TIMEOUT` | `30s` | HTTP write timeout |
| `IDLE_TIMEOUT` | `60s` | HTTP idle timeout |
| `DB_HOST` | `localhost` | Host PostgreSQL |
| `DB_PORT` | `5432` | Port PostgreSQL |
| `DB_USER` | `postgres` | Username DB |
| `DB_PASSWORD` | `password` | Password DB |
| `DB_NAME` | `football_db` | Nama database |
| `DB_MAX_OPEN_CONNS` | `25` | Max open connections |
| `DB_MAX_IDLE_CONNS` | `10` | Max idle connections |
| `JWT_SECRET` | *(wajib diganti)* | Secret key JWT — **jangan gunakan default di production** |
| `JWT_EXPIRATION` | `24h` | Masa berlaku token |
| `ALLOWED_ORIGINS` | `http://localhost:3000` | Daftar origin CORS yang diizinkan, pisahkan dengan koma. Di `development` semua origin diizinkan (`*`). Di `production` hanya origin yang terdaftar yang diizinkan. |

---

## API Endpoints

### Base URL

**Production (Railway):**
```
https://test-ayo-api-production.up.railway.app/api/v1
```

**Local:**
```
http://localhost:8080/api/v1
```

### Health Check

```
GET /health
```

---

### Auth

#### Register Admin

```
POST /api/v1/auth/register
```

**Request Body:**
```json
{
  "name": "Admin XYZ",
  "email": "admin@xyz.com",
  "password": "password123"
}
```

**Response:**
```json
{
  "status": "success",
  "message": "admin registered successfully",
  "data": {
    "id": 1,
    "name": "Admin XYZ",
    "email": "admin@xyz.com"
  }
}
```

---

#### Login

```
POST /api/v1/auth/login
```

**Request Body:**
```json
{
  "email": "admin@xyz.com",
  "password": "password123"
}
```

**Response:**
```json
{
  "status": "success",
  "message": "login successful",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "name": "Admin XYZ",
      "email": "admin@xyz.com"
    }
  }
}
```

---

#### Logout

```
POST /api/v1/auth/logout
Authorization: Bearer <token>
```

---

> **Catatan:** Semua endpoint di bawah ini membutuhkan header:
> ```
> Authorization: Bearer <token>
> ```

---

### Teams

#### Buat Tim

```
POST /api/v1/teams
```

**Request Body:**
```json
{
  "name": "Persija Jakarta",
  "logo": "https://example.com/logo.png",
  "year_founded": 1928,
  "address": "Jl. Menteng Raya No.71",
  "city": "Jakarta"
}
```

---

#### Daftar Semua Tim

```
GET /api/v1/teams
```

**Query Parameters:**

| Parameter | Tipe | Default | Keterangan |
|---|---|---|---|
| `page` | int | `1` | Nomor halaman |
| `limit` | int | `20` | Jumlah data per halaman (max: 50) |
| `search` | string | - | Filter berdasarkan nama tim atau kota |

**Contoh:** `GET /api/v1/teams?page=1&limit=10&search=jakarta`

**Response:**
```json
{
  "status": "success",
  "message": "teams retrieved successfully",
  "data": {
    "items": [ { "id": 1, "name": "Garuda FC", "city": "Jakarta", "..." } ],
    "meta": {
      "page": 1,
      "limit": 10,
      "total": 8,
      "total_pages": 1,
      "has_next": false,
      "has_prev": false
    }
  }
}
```

---

#### Detail Tim

```
GET /api/v1/teams/:id
```

---

#### Update Tim

```
PUT /api/v1/teams/:id
```

**Request Body** (semua field opsional):
```json
{
  "name": "Persija Jakarta FC",
  "city": "Jakarta"
}
```

---

#### Hapus Tim (Soft Delete)

```
DELETE /api/v1/teams/:id
```

---

### Players

#### Tambah Pemain ke Tim

```
POST /api/v1/teams/:team_id/players
```

**Request Body:**
```json
{
  "name": "Bambang Pamungkas",
  "height": 172.5,
  "weight": 68.0,
  "position": "penyerang",
  "jersey_number": 20
}
```

> Posisi yang valid: `penyerang`, `gelandang`, `bertahan`, `penjaga gawang`
>
> Nomor punggung (1–99) harus unik dalam satu tim.

---

#### Daftar Pemain dalam Tim

```
GET /api/v1/teams/:team_id/players
```

**Query Parameters:**

| Parameter | Tipe | Default | Keterangan |
|---|---|---|---|
| `page` | int | `1` | Nomor halaman |
| `limit` | int | `20` | Jumlah data per halaman (max: 50) |
| `search` | string | - | Filter berdasarkan nama pemain |
| `position` | string | - | Filter posisi: `penyerang` \| `gelandang` \| `bertahan` \| `penjaga gawang` |

**Contoh:** `GET /api/v1/teams/1/players?position=penyerang&search=budi`

---

#### Detail Pemain

```
GET /api/v1/players/:id
```

---

#### Update Pemain

```
PUT /api/v1/players/:id
```

**Request Body** (semua field opsional):
```json
{
  "name": "Bambang Pamungkas",
  "height": 173.0,
  "position": "gelandang",
  "jersey_number": 9
}
```

---

#### Hapus Pemain (Soft Delete)

```
DELETE /api/v1/players/:id
```

---

### Matches

#### Buat Jadwal Pertandingan

```
POST /api/v1/matches
```

**Request Body:**
```json
{
  "match_date": "2025-04-01",
  "match_time": "19:00",
  "home_team_id": 1,
  "away_team_id": 2
}
```

> Format `match_date`: YYYY-MM-DD. Format `match_time`: HH:MM.

---

#### Daftar Semua Pertandingan

```
GET /api/v1/matches
```

**Query Parameters:**

| Parameter | Tipe | Default | Keterangan |
|---|---|---|---|
| `page` | int | `1` | Nomor halaman |
| `limit` | int | `20` | Jumlah data per halaman (max: 50) |
| `status` | string | - | Filter status: `scheduled` \| `completed` |
| `search` | string | - | Filter berdasarkan nama tim home atau away |

**Contoh:** `GET /api/v1/matches?status=scheduled&page=1&limit=10`

---

#### Detail Pertandingan

```
GET /api/v1/matches/:id
```

---

#### Update Jadwal Pertandingan

```
PUT /api/v1/matches/:id
```

> Tidak dapat mengupdate pertandingan yang sudah selesai (`status: completed`).

**Request Body** (semua field opsional):
```json
{
  "match_date": "2025-04-02",
  "match_time": "20:00",
  "home_team_id": 1,
  "away_team_id": 3
}
```

---

#### Hapus Jadwal Pertandingan (Soft Delete)

```
DELETE /api/v1/matches/:id
```

---

#### Laporkan Hasil Pertandingan

```
POST /api/v1/matches/:id/result
```

**Request Body:**
```json
{
  "home_score": 3,
  "away_score": 1,
  "goals": [
    { "player_id": 5, "minute": 12 },
    { "player_id": 5, "minute": 45 },
    { "player_id": 8, "minute": 67 },
    { "player_id": 11, "minute": 80 }
  ]
}
```

> - Pemain yang mencetak gol harus terdaftar pada salah satu tim yang bertanding.
> - Endpoint ini bisa dipanggil ulang untuk koreksi hasil (idempotent — gol lama dihapus, diganti yang baru).
> - Setelah dilaporkan, status pertandingan menjadi `completed`.

---

#### Lihat Hasil Pertandingan

```
GET /api/v1/matches/:id/result
```

**Response:**
```json
{
  "status": "success",
  "message": "match result retrieved successfully",
  "data": {
    "match_id": 1,
    "home_score": 3,
    "away_score": 1,
    "final_status": "Tim Home Menang",
    "goals": [
      { "player_id": 5, "player_name": "Bambang Pamungkas", "team_name": "Persija Jakarta", "minute": 12 },
      { "player_id": 5, "player_name": "Bambang Pamungkas", "team_name": "Persija Jakarta", "minute": 45 },
      { "player_id": 8, "player_name": "Ismed Sofyan", "team_name": "Persija Jakarta", "minute": 67 },
      { "player_id": 11, "player_name": "Samsul Arif", "team_name": "Arema FC", "minute": 80 }
    ],
    "created_at": "2025-04-01T21:30:00Z",
    "updated_at": "2025-04-01T21:30:00Z"
  }
}
```

---

### Reports

#### Laporan Semua Pertandingan

```
GET /api/v1/reports/matches
```

**Query Parameters:**

| Parameter | Tipe | Default | Keterangan |
|---|---|---|---|
| `page` | int | `1` | Nomor halaman |
| `limit` | int | `20` | Jumlah data per halaman (max: 50) |

**Response:**
```json
{
  "status": "success",
  "message": "match reports retrieved successfully",
  "data": {
    "items": [
      {
        "match_id": 1,
        "match_date": "2025-04-01",
        "match_time": "19:00",
        "home_team": "Garuda FC",
        "away_team": "Nusantara United",
        "home_score": 2,
        "away_score": 1,
        "match_status": "Tim Home Menang",
        "top_scorers": [
          { "player_id": 5, "player_name": "Budi Santoso", "team_name": "Garuda FC", "goal_count": 2 }
        ],
        "home_team_total_wins": 3,
        "away_team_total_wins": 1,
        "goals": [
          { "player_id": 5, "player_name": "Budi Santoso", "team_name": "Garuda FC", "minute": 23 }
        ]
      }
    ],
    "meta": {
      "page": 1,
      "limit": 20,
      "total": 12,
      "total_pages": 1,
      "has_next": false,
      "has_prev": false
    }
  }
}
```

---

#### Laporan Pertandingan Tertentu

```
GET /api/v1/reports/matches/:id
```

---

## Format Respons

Semua respons menggunakan format JSON:

```json
{
  "status": "success" | "error",
  "message": "deskripsi pesan",
  "data": { ... }
}
```

### Format Respons Paginated (endpoint list)

Endpoint list (`GET /teams`, `GET /teams/:id/players`, `GET /matches`, `GET /reports/matches`) mengembalikan format:

```json
{
  "status": "success",
  "message": "...",
  "data": {
    "items": [ ... ],
    "meta": {
      "page": 1,
      "limit": 20,
      "total": 88,
      "total_pages": 5,
      "has_next": true,
      "has_prev": false
    }
  }
}
```

| Field | Keterangan |
|---|---|
| `page` | Halaman saat ini |
| `limit` | Jumlah item per halaman |
| `total` | Total seluruh data |
| `total_pages` | Total halaman |
| `has_next` | Ada halaman berikutnya? |
| `has_prev` | Ada halaman sebelumnya? |

---

## Status Akhir Pertandingan

| Kondisi | Status |
|---|---|
| Skor home > skor away | `Tim Home Menang` |
| Skor away > skor home | `Tim Away Menang` |
| Skor sama | `Draw` |

---

## Keamanan

- Password di-hash menggunakan **bcrypt**
- Token JWT di-invalidate saat logout (session dihapus dari DB)
- Security headers: `X-Content-Type-Options`, `X-Frame-Options`, `X-XSS-Protection`, `Referrer-Policy`
- Request body dibatasi maksimal **5 MB**
- **Rate limiting per IP**: 10 request/detik, burst 30 — kelebihan request mendapat respons `429 Too Many Requests`
- JWT Secret **wajib** diganti di environment production

---

## Database Schema

Semua tabel menggunakan soft delete (kolom `deleted_at`).

```
users           → admin akun (id, name, email, password_hash)
user_sessions   → sesi login (id, user_id, expires_at)
teams           → tim sepak bola (id, name, logo, year_founded, address, city)
players         → pemain (id, team_id, name, height, weight, position, jersey_number)
matches         → jadwal pertandingan (id, home_team_id, away_team_id, match_date, status)
match_results   → hasil pertandingan (id, match_id, home_score, away_score)
goals           → detail gol (id, match_id, player_id, minute)
```

---

## Seeder Data Awal

Seeder otomatis berjalan saat pertama kali app dijalankan dan **hanya aktif jika database masih kosong** (idempoten).

| Tabel | Jumlah | Keterangan |
|---|---|---|
| `users` | 1 | Admin: `admin@xyz.com` / `password123` |
| `teams` | 8 | Tim dari berbagai kota di Indonesia |
| `players` | 88 | 11 pemain per tim (1 GK, 3 DEF, 3 MID, 4 FWD) |
| `matches` | 16 | 12 completed (3 round) + 4 scheduled (round 4) |
| `match_results` | 12 | Hasil pertandingan yang sudah selesai |
| `goals` | 31 | Detail gol per pertandingan |

**Tim yang tersedia:**

| # | Tim | Kota |
|---|---|---|
| 1 | Garuda FC | Jakarta |
| 2 | Nusantara United | Bandung |
| 3 | Persija Muda | Jakarta |
| 4 | Elang Jawa FC | Surabaya |
| 5 | Sriwijaya Warriors | Palembang |
| 6 | Borneo Putra | Balikpapan |
| 7 | Makassar United | Makassar |
| 8 | Bali Island FC | Denpasar |

---

## Testing

Test suite mencakup service layer, handler layer, middleware, dan entity:

| Package | Coverage |
|---|---|
| `domain/entities` | 100% |
| `middleware` | 93.5% |
| `handlers` | 86.1% |
| `services` | 81.4% |
| **Total** | **~84.6%** |

Struktur test:
```
internal/
├── mocks/
│   ├── repositories.go   # Mock semua repository interface
│   └── services.go        # Mock semua service interface
├── services/*_test.go     # Unit test business logic
├── handlers/*_test.go     # Unit test HTTP handlers
├── middleware/middleware_test.go
└── domain/entities/match_result_test.go
```

---

## Asumsi

1. Satu user admin dapat mengelola semua tim (tidak ada pemisahan hak akses per tim).
2. `match_date` menyimpan tanggal **dan** waktu pertandingan dalam satu field.
3. Laporan hasil pertandingan dapat dikoreksi selama status masih `completed` — gol sebelumnya di-soft-delete dan diganti yang baru.
4. Akumulasi kemenangan dihitung dari semua pertandingan yang sudah selesai **hingga tanggal pertandingan tersebut** (inklusif).
5. Top scorer adalah pemain dengan jumlah gol terbanyak dalam satu pertandingan; bisa lebih dari satu pemain jika jumlah gol sama.
