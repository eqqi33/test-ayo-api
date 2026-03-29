# Football Team Management API

REST API untuk manajemen tim sepak bola amatir **Perusahaan XYZ**.

---

## Live Demo

| Layanan | URL |
|---|---|
| **Frontend (Integrasi API)** | https://test-ayo-frontend-production.up.railway.app/login |
| **API Base URL (Production)** | https://test-ayo-api-production.up.railway.app/api/v1 |
| **Swagger UI (Online)** | https://test-ayo-api-production.up.railway.app/swagger/index.html |

> Untuk melihat integrasi API dengan frontend secara langsung, buka **https://test-ayo-frontend-production.up.railway.app/login**.
> Login menggunakan akun seeder: `admin@xyz.com` / `password123`.

## Dokumentasi Lengkap

Dokumentasi API lengkap (termasuk contoh request/response, tabel query parameter, dan panduan integrasi frontend) tersedia dalam format Word:

📄 **[`docs/Football_API_Documentation.docx`](./Football_API_Documentation.docx)**

---

## Daftar Isi

- [Setup & Konfigurasi](#setup--konfigurasi)
- [Cara Menjalankan](#cara-menjalankan)
- [Autentikasi](#autentikasi)
- [Format Response](#format-response)
- [Endpoints](#endpoints)
  - [Auth](#auth)
  - [Teams](#teams)
  - [Players](#players)
  - [Matches](#matches)
  - [Reports](#reports)
  - [Health](#health)
- [Import ke Postman](#import-ke-postman)

---

## Setup & Konfigurasi

Konfigurasi dilakukan melalui environment variable (atau file `.env`):

| Variable | Default | Keterangan |
|---|---|---|
| `SERVER_PORT` | `8080` | Port server |
| `DB_HOST` | `localhost` | Host PostgreSQL |
| `DB_PORT` | `5432` | Port PostgreSQL |
| `DB_USER` | `postgres` | Username database |
| `DB_PASSWORD` | `password` | Password database |
| `DB_NAME` | `football_db` | Nama database |
| `JWT_SECRET` | `super-secret-jwt-key-change-in-production` | Secret key JWT — **wajib diganti di production** |
| `JWT_EXPIRATION` | `24h` | Durasi token JWT |
| `ALLOWED_ORIGINS` | `http://localhost:3000` | Daftar origin CORS yang diizinkan (pisahkan dengan koma). Di `development` semua origin diizinkan (`*`). Di `production` hanya origin terdaftar yang diizinkan. |

---

## Cara Menjalankan

### Menggunakan Docker Compose

```bash
docker-compose up --build
```

### Manual

```bash
# Jalankan PostgreSQL terlebih dahulu, lalu:
go run cmd/api/main.go
```

Server berjalan di: `http://localhost:8080`

---

## Autentikasi

API menggunakan **JWT Bearer Token**.

1. Daftar akun via `POST /api/v1/auth/register`
2. Login via `POST /api/v1/auth/login` → salin `token` dari response
3. Sertakan token di setiap request yang memerlukan autentikasi:

```
Authorization: Bearer <token>
```

Token berlaku selama **24 jam** (sesuai `JWT_EXPIRATION`).

---

## Format Response

Seluruh response menggunakan format berikut:

```json
{
  "status": "success",
  "message": "deskripsi singkat",
  "data": {}
}
```

Untuk error:

```json
{
  "status": "error",
  "message": "deskripsi kesalahan"
}
```

---

## Endpoints

### Base URL

**Production (Railway):**
```
https://test-ayo-api-production.up.railway.app/api/v1
```

**Local:**
```
http://localhost:8080/api/v1
```

---

### Auth

#### `POST /auth/register`

Daftarkan akun admin baru. **Tidak perlu token.**

**Request Body:**

```json
{
  "name": "Admin XYZ",
  "email": "admin@xyz.com",
  "password": "password123"
}
```

| Field | Type | Required | Constraint |
|---|---|---|---|
| `name` | string | Ya | min 2, max 100 karakter |
| `email` | string | Ya | format email valid, unik |
| `password` | string | Ya | min 8 karakter |

**Response `201 Created`:**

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

**Error:**

| Kode | Pesan |
|---|---|
| `400` | Validasi input gagal |
| `409` | Email sudah terdaftar |

---

#### `POST /auth/login`

Login dan dapatkan token JWT. **Tidak perlu token.**

**Request Body:**

```json
{
  "email": "admin@xyz.com",
  "password": "password123"
}
```

**Response `200 OK`:**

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

**Error:**

| Kode | Pesan |
|---|---|
| `401` | Email atau password salah |

---

#### `POST /auth/logout`

Logout dan invalidasi session. **Perlu token.**

**Response `200 OK`:**

```json
{
  "status": "success",
  "message": "logout successful"
}
```

---

### Teams

> Semua endpoint Teams memerlukan `Authorization: Bearer <token>`

#### `POST /teams` — Buat Tim

**Request Body:**

```json
{
  "name": "Garuda FC",
  "logo": "https://example.com/logo.png",
  "year_founded": 2010,
  "address": "Jl. Merdeka No. 1",
  "city": "Jakarta"
}
```

| Field | Type | Required | Constraint |
|---|---|---|---|
| `name` | string | Ya | min 2, max 100 karakter, unik |
| `year_founded` | integer | Ya | antara 1800–2100 |
| `address` | string | Ya | — |
| `city` | string | Ya | — |
| `logo` | string | Tidak | URL logo |

**Response `201 Created`:**

```json
{
  "status": "success",
  "message": "team created successfully",
  "data": {
    "id": 1,
    "name": "Garuda FC",
    "logo": "https://example.com/logo.png",
    "year_founded": 2010,
    "address": "Jl. Merdeka No. 1",
    "city": "Jakarta",
    "created_at": "2025-04-01T10:00:00Z",
    "updated_at": "2025-04-01T10:00:00Z"
  }
}
```

**Error:** `409` nama sudah ada

---

#### `GET /teams` — Ambil Semua Tim

Tidak ada request body.

**Response `200 OK`:** Array dari objek tim.

---

#### `GET /teams/:id` — Ambil Tim berdasarkan ID

**Response `200 OK`:** Objek tim. **Error:** `404` tidak ditemukan.

---

#### `PUT /teams/:id` — Update Tim

Semua field **opsional** — hanya field yang dikirim yang diupdate.

```json
{
  "name": "Garuda FC",
  "logo": "https://example.com/new-logo.png",
  "year_founded": 2011,
  "address": "Jl. Merdeka No. 2",
  "city": "Bandung"
}
```

---

#### `DELETE /teams/:id` — Hapus Tim (Soft Delete)

**Response `200 OK`:** `{ "status": "success", "message": "team deleted successfully" }`

---

### Players

> Semua endpoint Players memerlukan `Authorization: Bearer <token>`

#### `POST /teams/:team_id/players` — Tambah Pemain ke Tim

**Request Body:**

```json
{
  "name": "Budi Santoso",
  "height": 175.5,
  "weight": 68.0,
  "position": "penyerang",
  "jersey_number": 9
}
```

| Field | Type | Required | Constraint |
|---|---|---|---|
| `name` | string | Ya | min 2, max 100 karakter |
| `height` | number | Ya | angka positif (cm) |
| `weight` | number | Ya | angka positif (kg) |
| `position` | string | Ya | lihat nilai valid di bawah |
| `jersey_number` | integer | Ya | antara 1–99, unik per tim |

**Nilai `position` yang valid:**

| Nilai | Keterangan |
|---|---|
| `penyerang` | Striker / Forward |
| `gelandang` | Midfielder |
| `bertahan` | Defender |
| `penjaga gawang` | Goalkeeper |

**Response `201 Created`:**

```json
{
  "status": "success",
  "message": "player created successfully",
  "data": {
    "id": 1,
    "team_id": 1,
    "team": { "id": 1, "name": "Garuda FC" },
    "name": "Budi Santoso",
    "height": 175.5,
    "weight": 68.0,
    "position": "penyerang",
    "jersey_number": 9,
    "created_at": "2025-04-01T10:00:00Z",
    "updated_at": "2025-04-01T10:00:00Z"
  }
}
```

**Error:**

| Kode | Pesan |
|---|---|
| `400` | Posisi tidak valid |
| `404` | Tim tidak ditemukan |
| `409` | Nomor punggung sudah dipakai di tim ini |

---

#### `GET /teams/:team_id/players` — Semua Pemain dalam Tim

---

#### `GET /players/:id` — Pemain berdasarkan ID

---

#### `PUT /players/:id` — Update Pemain

Semua field opsional. Tim pemain tidak bisa diubah.

```json
{
  "name": "Budi Santoso Jr",
  "height": 176.0,
  "weight": 69.5,
  "position": "gelandang",
  "jersey_number": 10
}
```

---

#### `DELETE /players/:id` — Hapus Pemain (Soft Delete)

---

### Matches

> Semua endpoint Matches memerlukan `Authorization: Bearer <token>`

#### `POST /matches` — Buat Jadwal Pertandingan

**Request Body:**

```json
{
  "match_date": "2025-04-15",
  "match_time": "19:00",
  "home_team_id": 1,
  "away_team_id": 2
}
```

| Field | Type | Required | Constraint |
|---|---|---|---|
| `match_date` | string | Ya | format `YYYY-MM-DD` |
| `match_time` | string | Ya | format `HH:MM` (24 jam) |
| `home_team_id` | integer | Ya | ID tim yang ada |
| `away_team_id` | integer | Ya | ID tim yang ada, ≠ `home_team_id` |

**Response `201 Created`:**

```json
{
  "status": "success",
  "message": "match scheduled successfully",
  "data": {
    "id": 1,
    "match_date": "2025-04-15",
    "match_time": "19:00",
    "home_team_id": 1,
    "away_team_id": 2,
    "home_team": { "id": 1, "name": "Garuda FC" },
    "away_team": { "id": 2, "name": "Nusantara United" },
    "status": "scheduled",
    "created_at": "2025-04-01T10:00:00Z",
    "updated_at": "2025-04-01T10:00:00Z"
  }
}
```

**`status` values:** `scheduled` | `completed`

---

#### `GET /matches` — Semua Pertandingan

---

#### `GET /matches/:id` — Pertandingan berdasarkan ID

---

#### `PUT /matches/:id` — Update Jadwal

Semua field opsional. **Tidak bisa update pertandingan yang sudah `completed`.**

---

#### `DELETE /matches/:id` — Hapus Pertandingan (Soft Delete)

---

#### `POST /matches/:id/result` — Laporkan Hasil Pertandingan

**Request Body:**

```json
{
  "home_score": 2,
  "away_score": 1,
  "goals": [
    { "player_id": 1, "minute": 23 },
    { "player_id": 1, "minute": 67 },
    { "player_id": 5, "minute": 45 }
  ]
}
```

| Field | Type | Required | Constraint |
|---|---|---|---|
| `home_score` | integer | Ya | ≥ 0 |
| `away_score` | integer | Ya | ≥ 0 |
| `goals` | array | Ya | detail gol per pemain |
| `goals[].player_id` | integer | Ya | ID pemain yang mencetak gol |
| `goals[].minute` | integer | Ya | antara 1–120 |

**Aturan penting:**
- `home_score` **harus** sama dengan jumlah gol pemain dari tim home
- `away_score` **harus** sama dengan jumlah gol pemain dari tim away
- Setiap pemain di `goals` harus anggota dari salah satu tim yang bertanding
- Bisa di-report ulang untuk koreksi (gol lama dihapus, diganti yang baru)
- Status match otomatis berubah menjadi `completed`

**Response `200 OK`:**

```json
{
  "status": "success",
  "message": "match result reported successfully",
  "data": {
    "match_id": 1,
    "home_score": 2,
    "away_score": 1,
    "final_status": "Tim Home Menang",
    "goals": [
      { "player_id": 1, "player_name": "Budi Santoso", "team_name": "Garuda FC", "minute": 23 },
      { "player_id": 1, "player_name": "Budi Santoso", "team_name": "Garuda FC", "minute": 67 },
      { "player_id": 5, "player_name": "Andi Wijaya", "team_name": "Nusantara United", "minute": 45 }
    ],
    "created_at": "2025-04-15T21:00:00Z",
    "updated_at": "2025-04-15T21:00:00Z"
  }
}
```

**`final_status` values:** `Tim Home Menang` | `Tim Away Menang` | `Draw`

---

#### `GET /matches/:id/result` — Ambil Hasil Pertandingan

**Response `200 OK`:** Sama dengan response Report Result.

**Error:** `404` jika hasil belum pernah dilaporkan.

---

### Reports

> Semua endpoint Reports memerlukan `Authorization: Bearer <token>`

#### `GET /reports/matches` — Laporan Semua Pertandingan Selesai

Mengembalikan laporan semua pertandingan dengan status `completed`, urut dari terbaru.

**Response `200 OK`:**

```json
{
  "status": "success",
  "message": "match reports retrieved successfully",
  "data": [
    {
      "match_id": 1,
      "match_date": "2025-04-15",
      "match_time": "19:00",
      "home_team": "Garuda FC",
      "away_team": "Nusantara United",
      "home_score": 2,
      "away_score": 1,
      "match_status": "Tim Home Menang",
      "top_scorers": [
        {
          "player_id": 1,
          "player_name": "Budi Santoso",
          "team_name": "Garuda FC",
          "goal_count": 2
        }
      ],
      "home_team_total_wins": 3,
      "away_team_total_wins": 1,
      "goals": [
        { "player_id": 1, "player_name": "Budi Santoso", "team_name": "Garuda FC", "minute": 23 },
        { "player_id": 1, "player_name": "Budi Santoso", "team_name": "Garuda FC", "minute": 67 },
        { "player_id": 5, "player_name": "Andi Wijaya", "team_name": "Nusantara United", "minute": 45 }
      ]
    }
  ]
}
```

**Keterangan field laporan:**

| Field | Keterangan |
|---|---|
| `match_status` | Status akhir: `Tim Home Menang` / `Tim Away Menang` / `Draw` |
| `top_scorers` | Pemain pencetak gol terbanyak dalam pertandingan ini |
| `home_team_total_wins` | Akumulasi kemenangan tim home dari semua pertandingan mereka s.d. saat ini |
| `away_team_total_wins` | Akumulasi kemenangan tim away dari semua pertandingan mereka s.d. saat ini |
| `goals` | Detail semua gol: siapa mencetak gol di menit ke berapa |

---

#### `GET /reports/matches/:id` — Laporan Satu Pertandingan

**Response `200 OK`:** Sama dengan satu item dari response di atas.

**Error:**

| Kode | Pesan |
|---|---|
| `404` | Pertandingan tidak ditemukan atau hasil belum dilaporkan |

---

### Health

#### `GET /health` — Health Check

Tidak memerlukan autentikasi.

**Response `200 OK`:**

```json
{
  "status": "healthy",
  "timestamp": "2025-04-01T10:00:00Z",
  "database": "connected"
}
```

**Response `503 Service Unavailable`** jika database tidak bisa diakses.

---

## Import ke Postman

1. Buka **Postman**
2. Klik **Import** (pojok kiri atas)
3. Drag & drop atau pilih file:
   - `Football_API.postman_collection.json` — semua request + contoh response
   - `Football_API.postman_environment.json` — environment variable (base_url, token)
4. Di pojok kanan atas Postman, pilih environment **Football API - Local**
5. Jalankan **Register** lalu **Login** — token otomatis tersimpan oleh test script
6. Semua request lainnya siap digunakan

---

## Ringkasan Semua Endpoint

| Method | Path | Auth | Keterangan |
|---|---|---|---|
| `POST` | `/api/v1/auth/register` | — | Daftar admin |
| `POST` | `/api/v1/auth/login` | — | Login |
| `POST` | `/api/v1/auth/logout` | ✓ | Logout |
| `POST` | `/api/v1/teams` | ✓ | Buat tim |
| `GET` | `/api/v1/teams` | ✓ | Semua tim |
| `GET` | `/api/v1/teams/:id` | ✓ | Detail tim |
| `PUT` | `/api/v1/teams/:id` | ✓ | Update tim |
| `DELETE` | `/api/v1/teams/:id` | ✓ | Hapus tim |
| `POST` | `/api/v1/teams/:team_id/players` | ✓ | Tambah pemain ke tim |
| `GET` | `/api/v1/teams/:team_id/players` | ✓ | Semua pemain dalam tim |
| `GET` | `/api/v1/players/:id` | ✓ | Detail pemain |
| `PUT` | `/api/v1/players/:id` | ✓ | Update pemain |
| `DELETE` | `/api/v1/players/:id` | ✓ | Hapus pemain |
| `POST` | `/api/v1/matches` | ✓ | Buat jadwal pertandingan |
| `GET` | `/api/v1/matches` | ✓ | Semua pertandingan |
| `GET` | `/api/v1/matches/:id` | ✓ | Detail pertandingan |
| `PUT` | `/api/v1/matches/:id` | ✓ | Update jadwal |
| `DELETE` | `/api/v1/matches/:id` | ✓ | Hapus pertandingan |
| `POST` | `/api/v1/matches/:id/result` | ✓ | Laporkan hasil pertandingan |
| `GET` | `/api/v1/matches/:id/result` | ✓ | Ambil hasil pertandingan |
| `GET` | `/api/v1/reports/matches` | ✓ | Laporan semua pertandingan selesai |
| `GET` | `/api/v1/reports/matches/:id` | ✓ | Laporan satu pertandingan |
| `GET` | `/health` | — | Health check |
