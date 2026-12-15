# API Perpustakaan — Golang Backend

Backend REST API sistem manajemen perpustakaan yang dibangun dengan **Golang**, **Chi v5**, **MySQL + GORM**, **JWT Authentication**, serta integrasi dua Public API (**Open Library** & **Crossref**) menggunakan prinsip **Clean Architecture**.

Seluruh nama database, 5 tabel, kolom MySQL, dan field JSON menggunakan **Bahasa Indonesia** secara konsisten, dilengkapi **Docker Compose**, koleksi **Bruno** & **Postman/Hoppscotch**, serta unit & integration test.

---

## Daftar Isi

- [Tech Stack](#tech-stack)
- [Fitur Utama](#fitur-utama)
- [Arsitektur & Struktur Proyek](#arsitektur--struktur-proyek)
- [Skema Database & ERD](#skema-database--erd)
- [Prasyarat & Instalasi](#prasyarat--instalasi)
- [Konfigurasi Environment](#konfigurasi-environment)
- [Cara Menjalankan Aplikasi](#cara-menjalankan-aplikasi)
- [Format Response & Kode Status HTTP](#format-response--kode-status-http)
- [Dokumentasi Endpoint API](#dokumentasi-endpoint-api)
- [Contoh Alur Penggunaan](#contoh-alur-penggunaan)
- [Testing & Review Database](#testing--review-database)

---

## Tech Stack

| Kategori | Teknologi / Library | Keterangan |
|---|---|---|
| **Bahasa** | Go `1.27.1` | Standard library HTTP server + graceful shutdown |
| **HTTP Router** | `github.com/go-chi/chi/v5` (`v5.5.0`) + `github.com/go-chi/cors` (`v1.2.2`) | Routing modular, middleware, CORS, timeout |
| **Database & ORM** | MySQL `8.0` + `gorm.io/gorm` (`v1.31.2`) + `gorm.io/driver/mysql` (`v1.6.0`) | Connection pooling, transaksi, `AutoMigrate`, `TranslateError` |
| **Autentikasi** | `github.com/golang-jwt/jwt/v5` (`v5.4.0`) + `golang.org/x/crypto` (`bcrypt`) | Token JWT HS256 & password hashing |
| **Konfigurasi** | `github.com/joho/godotenv` (`v1.5.1`) | Loader variabel `.env` |
| **Public API** | [Open Library API](https://openlibrary.org/developers/api) & [Crossref REST API](https://api.crossref.org) | Pencarian buku/karya ilmiah, lookup ISBN/DOI, & impor otomatis |
| **Container** | Docker (multi-stage Alpine non-root) & Docker Compose | Menjalankan API + MySQL 8.0 dalam satu perintah |
| **API Testing** | `go test`, **Bruno** (`bruno/`), **Postman / Hoppscotch** (`docs/postman_collection.json`) | Automated test + koleksi request siap pakai |

---

## Fitur Utama

- **Autentikasi & Otorisasi (JWT + Bcrypt)**
  - `Register`, `Login`, dan `Get Profile (/me)` dengan validasi input dan hashing password `bcrypt`.
  - Middleware verifikasi `Bearer` token (`Auth`) serta helper pembatasan peran (`RequireRole`) untuk peran `admin` dan `anggota`.
- **Full CRUD 5 Tabel Berelasi**
  - Manajemen lengkap `pengguna`, `penulis`, `kategori`, `buku`, dan `peminjaman`.
  - Pencarian & filter daftar buku berdasarkan kata kunci judul/ISBN (`cari`), `penulis_id`, dan `kategori_id`.
  - Proteksi integritas data: menolak duplikat (`email`, `nama` kategori, `isbn`) dan menolak penghapusan data induk yang masih direferensikan (`ON DELETE RESTRICT` → `409 Conflict`).
- **Manajemen Stok Transaksional (Atomic)**
  - Meminjam buku (`POST /api/v1/borrowings`) otomatis mengurangi `stok` sebanyak `1` di dalam transaksi MySQL (menolak dengan `409 Conflict` jika stok habis; `batas_kembali` default 14 hari jika tidak diisi).
  - Mengubah status ke `dikembalikan` otomatis mengisi `tanggal_kembali` dan mengembalikan `stok` (`+1`).
  - Menghapus data peminjaman yang belum dikembalikan juga otomatis mengembalikan `stok` (`+1`).
- **Kontrol Kepemilikan Peminjaman**
  - Pengguna dengan peran `anggota` hanya dapat melihat, memperbarui, dan menghapus peminjaman miliknya sendiri (`403 Forbidden` jika mengakses milik orang lain).
  - Pengguna dengan peran `admin` dapat mengakses seluruh data peminjaman.
- **Integrasi Open Library & Crossref Public API**
  - Cari buku & lookup detail via ISBN (Open Library) maupun cari karya ilmiah/buku & lookup via DOI (Crossref *Polite Pool*).
  - Endpoint impor (`POST /import/{isbn}` & `POST /import/{doi}`) otomatis mengambil metadata lalu melakukan *find-or-create* pada tabel `penulis` dan `kategori` sebelum menyimpan ke tabel `buku`.
- **Developer-Friendly Setup**
  - Saat `DB_AUTO_MIGRATE=true`, server otomatis membuat database `perpustakaan_db` jika belum ada (`Error 1049`) dan menyinkronkan ke-5 tabelnya.
  - Graceful shutdown saat menerima sinyal `SIGINT`/`SIGTERM`.

---

## Arsitektur & Struktur Proyek

Proyek ini menerapkan **Clean Architecture** dengan pemisahan tanggung jawab antar layer dan *dependency injection* berbasis interface:

```mermaid
flowchart LR
    Client["Client (Bruno / Postman / Hoppscotch)"] --> Router["Chi Router & Middleware (CORS, Logger, Timeout, JWT)"]
    Router --> Handler["Handler Layer (Decode JSON, Validasi DTO, Error Mapping)"]
    Handler --> Service["Service Layer (Business Logic, Ownership, Import)"]
    Service --> Repo["Repository Layer (GORM MySQL & Transaksi)"]
    Service --> ExtAPI["External Clients (Open Library & Crossref)"]
    Repo --> DB[("MySQL 8.0 (perpustakaan_db)")]
    ExtAPI --> OL["openlibrary.org"]
    ExtAPI --> CR["api.crossref.org"]
```

### Struktur Direktori

```text
.
├── cmd/
│   └── api/
│       └── main.go                     # Entry point, Dependency Injection, graceful shutdown
├── internal/
│   ├── config/                         # Loader konfigurasi dari .env (App, DB, JWT, OpenLibrary, Crossref)
│   ├── database/                       # Koneksi pool GORM MySQL, auto-create DB, & AutoMigrate
│   ├── model/                          # 5 model GORM (pengguna, penulis, kategori, buku, peminjaman)
│   ├── dto/                            # Request/response struct & validasi field JSON
│   ├── repository/                     # Interface & implementasi query GORM + transaksi stok
│   ├── service/                        # Business logic, cek relasi, kontrol akses, & impor buku
│   ├── handler/                        # HTTP handler Chi & pemetaan error terpusat
│   ├── middleware/                     # Middleware JWT Auth & RequireRole
│   └── router/                         # Registrasi seluruh route Chi v5 + integration test
├── pkg/
│   ├── jwt/                            # Generator & validator JWT HS256 + unit test
│   ├── password/                       # Helper bcrypt hash & verify + unit test
│   ├── response/                       # Envelope JSON standar & strict JSON decoder
│   ├── openlibrary/                    # HTTP client Open Library API + unit test
│   └── crossref/                       # HTTP client Crossref API (Polite Pool) + unit test
├── migrations/
│   └── 001_init.sql                    # Skema DDL MySQL lengkap untuk 5 tabel
├── bruno/                              # Koleksi Bruno siap pakai (environments/Local.bru + 30 endpoint .bru)
├── docs/
│   └── postman_collection.json         # Koleksi siap import untuk Postman & Hoppscotch
├── Dockerfile                          # Multi-stage build Go -> Alpine non-root
├── docker-compose.yml                  # Orkestrasi service API + MySQL 8.0
├── .dockerignore
├── .env.example                        # Template environment variables
├── Makefile                            # Shortcut perintah dev, test, migrasi, & Docker
└── README.md
```

---

## Skema Database & ERD

Database default bernama `perpustakaan_db` dengan **5 tabel** yang saling berelasi menggunakan Foreign Key (`ON UPDATE CASCADE`, `ON DELETE RESTRICT`):

```mermaid
erDiagram
    pengguna {
        bigint id PK
        varchar nama
        varchar email UK
        varchar kata_sandi_hash
        enum peran
        datetime dibuat_pada
        datetime diperbarui_pada
    }

    penulis {
        bigint id PK
        varchar nama
        text biografi
        varchar kewarganegaraan
        datetime dibuat_pada
        datetime diperbarui_pada
    }

    kategori {
        bigint id PK
        varchar nama UK
        text deskripsi
        datetime dibuat_pada
        datetime diperbarui_pada
    }

    buku {
        bigint id PK
        varchar judul
        varchar isbn UK
        int tahun_terbit
        int stok
        bigint penulis_id FK
        bigint kategori_id FK
        datetime dibuat_pada
        datetime diperbarui_pada
    }

    peminjaman {
        bigint id PK
        bigint pengguna_id FK
        bigint buku_id FK
        datetime tanggal_pinjam
        datetime batas_kembali
        datetime tanggal_kembali
        enum status
        text catatan
        datetime dibuat_pada
        datetime diperbarui_pada
    }

    penulis ||--o{ buku : "menulis"
    kategori ||--o{ buku : "mengelompokkan"
    pengguna ||--o{ peminjaman : "meminjam"
    buku ||--o{ peminjaman : "dipinjam_dalam"
```

### Ringkasan Tabel & Constraint

| Tabel | Kolom Utama | Nilai Enum / Constraint |
|---|---|---|
| `pengguna` | `id`, `nama`, `email`, `kata_sandi_hash`, `peran`, `dibuat_pada`, `diperbarui_pada` | `peran`: `admin` \| `anggota` (default `anggota`), `UNIQUE(email)` |
| `penulis` | `id`, `nama`, `biografi`, `kewarganegaraan`, `dibuat_pada`, `diperbarui_pada` | `INDEX(nama)` |
| `kategori` | `id`, `nama`, `deskripsi`, `dibuat_pada`, `diperbarui_pada` | `UNIQUE(nama)` |
| `buku` | `id`, `judul`, `isbn`, `tahun_terbit`, `stok`, `penulis_id`, `kategori_id`, `dibuat_pada`, `diperbarui_pada` | `UNIQUE(isbn)`, `INDEX(judul)`, FK → `penulis(id)` & `kategori(id)` |
| `peminjaman` | `id`, `pengguna_id`, `buku_id`, `tanggal_pinjam`, `batas_kembali`, `tanggal_kembali`, `status`, `catatan`, `dibuat_pada`, `diperbarui_pada` | `status`: `dipinjam` \| `dikembalikan` \| `terlambat` (default `dipinjam`), FK → `pengguna(id)` & `buku(id)` |

---

## Prasyarat & Instalasi

Pilih salah satu lingkungan yang kamu gunakan:

- **Menjalankan Lokal**: Go `1.27+` dan MySQL `8.0+`
- **Menjalankan via Container**: Docker & Docker Compose v2

### Clone & Siapkan Environment

```bash
git clone https://github.com/Nefaldi/BE_SUBMISSION.git
cd BE_SUBMISSION
cp .env.example .env
```

Lalu edit `.env` sesuai kredensial MySQL dan secret JWT di mesinmu (file `.env` sudah masuk `.gitignore` sehingga tidak ikut ter-commit).

---

## Konfigurasi Environment

| Variabel | Default | Keterangan |
|---|---|---|
| `APP_ENV` | `development` | Mode aplikasi (`development` menampilkan log query GORM; `production` mewajibkan `JWT_SECRET` kustom) |
| `APP_PORT` | `8080` | Port HTTP server |
| `DB_HOST` | `127.0.0.1` | Host server MySQL |
| `DB_PORT` | `3306` | Port server MySQL |
| `DB_USER` | `root` | Username MySQL |
| `DB_PASSWORD` | *(kosong)* | Password MySQL |
| `DB_NAME` | `perpustakaan_db` | Nama database target |
| `DB_AUTO_MIGRATE` | `true` | Jika `true`, otomatis membuat database (saat Error 1049) & menjalankan `AutoMigrate` |
| `JWT_SECRET` | `change-this-to-a-strong-random-secret-key` | Secret key untuk tanda tangan HS256 JWT *(wajib diganti di production)* |
| `JWT_EXPIRES_HOURS` | `24` | Masa berlaku token JWT dalam jam |
| `OPEN_LIBRARY_BASE_URL` | `https://openlibrary.org` | Base URL Open Library API |
| `OPEN_LIBRARY_USER_AGENT` | `LibraryAPI/1.0 (library-api@local)` | Header `User-Agent` untuk rate limit Open Library |
| `OPEN_LIBRARY_TIMEOUT_SECONDS` | `10` | Timeout request HTTP ke Open Library (detik) |
| `CROSSREF_BASE_URL` | `https://api.crossref.org` | Base URL Crossref REST API |
| `CROSSREF_MAILTO` | `library-api@example.com` | Email kontak untuk akses *Polite Pool* Crossref |
| `CROSSREF_USER_AGENT` | `LibraryAPI/1.0 (mailto:library-api@example.com)` | Header `User-Agent` untuk Crossref |
| `CROSSREF_TIMEOUT_SECONDS` | `10` | Timeout request HTTP ke Crossref (detik) |
| `DOCKER_DB_PORT` *(opsional)* | `3307` | Port MySQL container di host saat memakai Docker Compose |
| `DOCKER_DB_PASSWORD` *(opsional)* | `rootpassword` | Password `root` MySQL container di Docker Compose |

---

## Cara Menjalankan Aplikasi

### Opsi A — Docker Compose (Rekomendasi / Paling Cepat)

Otomatis menjalankan container **Go API** dan **MySQL 8.0** sekaligus menginisialisasi skema `migrations/001_init.sql`:

```bash
docker compose up --build -d
# atau
make docker-up
```

- **API**: `http://localhost:8080`
- **MySQL Container** (dari host, port `3307` agar tidak bentrok dengan MySQL lokal `3306`):
  ```bash
  mysql -h 127.0.0.1 -P 3307 -u root -prootpassword perpustakaan_db
  ```
- **Lihat log**: `docker compose logs -f api` (`make docker-logs`)
- **Hentikan**: `docker compose down` (`make docker-down`)
- **Reset container & volume DB**: `docker compose down -v` (`make docker-reset`)

### Opsi B — Lokal (Go + MySQL Lokal)

1. Pastikan service MySQL lokal aktif dan kredensial di `.env` sudah benar.
2. *(Opsional)* Jalankan skema SQL secara manual:
   ```bash
   mysql -u root -p < migrations/001_init.sql
   # atau
   make migrate-sql
   ```
   > Jika `DB_AUTO_MIGRATE=true`, langkah ini boleh dilewati karena server akan otomatis membuat `perpustakaan_db` dan 5 tabelnya saat start.
3. Jalankan server:
   ```bash
   go run ./cmd/api
   # atau
   make run
   ```
   Server aktif di `http://localhost:8080`.

### Daftar Shortcut `Makefile`

| Perintah | Fungsi |
|---|---|
| `make run` | Menjalankan server lokal (`go run ./cmd/api`) |
| `make build` | Build binary ke `bin/library-api` |
| `make test` | Menjalankan seluruh unit & integration test (`go test -v ./...`) |
| `make vet` | Analisis statis kode Go (`go vet ./...`) |
| `make tidy` | Merapikan dependency (`go mod tidy`) |
| `make migrate-sql` | Import `migrations/001_init.sql` ke MySQL lokal |
| `make docker-up` | Build & jalankan stack API + MySQL di background |
| `make docker-logs` | Mengikuti log container API |
| `make docker-down` | Menghentikan seluruh container |
| `make docker-reset` | Menghentikan container & menghapus volume database |

---

## Format Response & Kode Status HTTP

Seluruh endpoint mengembalikan struktur JSON envelope yang seragam:

**Response Sukses (`200` / `201`):**
```json
{
  "sukses": true,
  "pesan": "book created successfully",
  "data": { ... }
}
```

**Response Error Umum (`400` / `401` / `403` / `404` / `409` / `500` / `502`):**
```json
{
  "sukses": false,
  "pesan": "book is out of stock"
}
```

**Response Validasi Gagal (`422 Unprocessable Entity`):**
```json
{
  "sukses": false,
  "pesan": "validation failed",
  "kesalahan": {
    "nama": "nama must be at least 2 characters",
    "kata_sandi": "kata_sandi must be at least 6 characters"
  }
}
```

### Pemetaan Kode Status HTTP

| Kode | Arti | Contoh Kondisi |
|---|---|---|
| `200 OK` | Permintaan berhasil | GET, PUT, DELETE, Login |
| `201 Created` | Data berhasil dibuat | Register, Create resource, Import buku |
| `400 Bad Request` | Payload / parameter tidak valid | JSON rusak, field tak dikenal, parameter ID/filter salah, relasi ID tidak ditemukan |
| `401 Unauthorized` | Belum terautentikasi | Header `Authorization: Bearer <token>` hilang/salah, token kedaluwarsa, email/kata sandi salah |
| `403 Forbidden` | Tidak punya izin akses | `anggota` mengakses peminjaman milik pengguna lain |
| `404 Not Found` | Resource tidak ditemukan | ID/ISBN/DOI tidak ada atau endpoint tidak terdaftar |
| `405 Method Not Allowed` | Metode HTTP tidak didukung | Memanggil method yang salah pada endpoint |
| `409 Conflict` | Konflik data / aturan bisnis | Email/kategori/ISBN duplikat, stok buku habis, menghapus data induk yang masih berelasi |
| `422 Unprocessable Entity` | Validasi field gagal | Field wajib kosong atau panjang tidak sesuai aturan |
| `500 Internal Server Error` | Kesalahan internal server | Gagal query database tak terduga |
| `502 Bad Gateway` | Layanan eksternal bermasalah | Open Library atau Crossref tidak merespons / error |

---

## Dokumentasi Endpoint API

Base URL lokal: `http://localhost:8080`
Untuk endpoint bertanda **JWT**, sertakan header:
```http
Authorization: Bearer <token>
```

### 1. Health & Auth

| Method | Path | Auth | Keterangan |
|---|---|---|---|
| `GET` | `/health` | Public | Cek status server & waktu UTC |
| `POST` | `/api/v1/auth/register` | Public | Daftar akun baru (`nama`, `email`, `kata_sandi`) → otomatis dapat token JWT |
| `POST` | `/api/v1/auth/login` | Public | Login (`email`, `kata_sandi`) → mendapat token JWT |
| `GET` | `/api/v1/auth/me` | JWT | Ambil profil pengguna yang sedang login |

### 2. Penulis (`penulis`)

| Method | Path | Auth | Keterangan |
|---|---|---|---|
| `GET` | `/api/v1/authors` | Public | Ambil semua penulis |
| `GET` | `/api/v1/authors/{id}` | Public | Detail penulis beserta `daftar_buku` |
| `POST` | `/api/v1/authors` | JWT | Tambah penulis (`nama`, `biografi`, `kewarganegaraan`) |
| `PUT` | `/api/v1/authors/{id}` | JWT | Perbarui data penulis |
| `DELETE` | `/api/v1/authors/{id}` | JWT | Hapus penulis *(ditolak `409` jika masih memiliki buku)* |

### 3. Kategori (`kategori`)

| Method | Path | Auth | Keterangan |
|---|---|---|---|
| `GET` | `/api/v1/categories` | Public | Ambil semua kategori (urut nama A–Z) |
| `GET` | `/api/v1/categories/{id}` | Public | Detail kategori beserta `daftar_buku` |
| `POST` | `/api/v1/categories` | JWT | Tambah kategori (`nama` unik, `deskripsi`) |
| `PUT` | `/api/v1/categories/{id}` | JWT | Perbarui kategori |
| `DELETE` | `/api/v1/categories/{id}` | JWT | Hapus kategori *(ditolak `409` jika masih memiliki buku)* |

### 4. Buku (`buku`)

| Method | Path | Auth | Keterangan |
|---|---|---|---|
| `GET` | `/api/v1/books` | Public | Ambil semua buku; dukung query `?cari=&penulis_id=&kategori_id=` |
| `GET` | `/api/v1/books/{id}` | Public | Detail buku lengkap dengan relasi `penulis` & `kategori` |
| `POST` | `/api/v1/books` | JWT | Tambah buku (`judul`, `isbn`, `tahun_terbit`, `stok`, `penulis_id`, `kategori_id`) |
| `PUT` | `/api/v1/books/{id}` | JWT | Perbarui buku |
| `DELETE` | `/api/v1/books/{id}` | JWT | Hapus buku *(ditolak `409` jika memiliki riwayat peminjaman)* |

### 5. Peminjaman (`peminjaman`)

| Method | Path | Auth | Keterangan |
|---|---|---|---|
| `GET` | `/api/v1/borrowings` | JWT | Daftar peminjaman (`anggota`: milik sendiri, `admin`: semua) |
| `GET` | `/api/v1/borrowings/{id}` | JWT | Detail peminjaman (cek kepemilikan) |
| `POST` | `/api/v1/borrowings` | JWT | Pinjam buku (`buku_id`, opsional `batas_kembali` & `catatan`) → `stok - 1` |
| `PUT` | `/api/v1/borrowings/{id}` | JWT | Update status/catatan (`status`: `dipinjam` \| `dikembalikan` \| `terlambat`) → `dikembalikan` mengembalikan `stok + 1` |
| `DELETE` | `/api/v1/borrowings/{id}` | JWT | Hapus peminjaman → mengembalikan `stok + 1` jika status belum `dikembalikan` |

### 6. Integrasi Public API (Open Library & Crossref)

| Method | Path | Auth | Keterangan |
|---|---|---|---|
| `GET` | `/api/v1/openlibrary/search?q=...&limit=10&page=1` | Public | Cari buku di Open Library (`limit` maks. `50`) |
| `GET` | `/api/v1/openlibrary/isbn/{isbn}` | Public | Lookup detail buku Open Library berdasarkan ISBN |
| `POST` | `/api/v1/openlibrary/import/{isbn}` | JWT | Impor buku Open Library ke MySQL (body opsional `{"stok": 5}`, default `1`) |
| `GET` | `/api/v1/crossref/search?q=...&tipe=book&limit=10&page=1` | Public | Cari karya/buku ilmiah di Crossref (`tipe` opsional, mis. `book`, `monograph`, `journal-article`) |
| `GET` | `/api/v1/crossref/works/{doi}` | Public | Lookup detail karya Crossref via DOI (mendukung karakter `/` di dalam DOI) |
| `POST` | `/api/v1/crossref/import/{doi}` | JWT | Impor karya/buku Crossref ke MySQL (body opsional `{"stok": 5}`, default `1`) |

---

## Contoh Alur Penggunaan

### 1. Register & Ambil Token

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "nama": "Anggota Satu",
    "email": "anggota@example.com",
    "kata_sandi": "password123"
  }'
```

### 2. Impor Buku Otomatis dari Open Library (ISBN) atau Crossref (DOI)

```bash
# Dari Open Library (otomatis buat penulis & kategori jika belum ada)
curl -X POST http://localhost:8080/api/v1/openlibrary/import/9780743273565 \
  -H "Authorization: Bearer <TOKEN_JWT>" \
  -H "Content-Type: application/json" \
  -d '{"stok": 5}'

# Dari Crossref
curl -X POST http://localhost:8080/api/v1/crossref/import/10.1037/0003-066X.59.1.29 \
  -H "Authorization: Bearer <TOKEN_JWT>" \
  -H "Content-Type: application/json" \
  -d '{"stok": 3}'
```

### 3. Pinjam & Kembalikan Buku

```bash
# Pinjam buku ID 1 (stok otomatis berkurang 1, batas_kembali default +14 hari)
curl -X POST http://localhost:8080/api/v1/borrowings \
  -H "Authorization: Bearer <TOKEN_JWT>" \
  -H "Content-Type: application/json" \
  -d '{"buku_id": 1, "catatan": "Pinjam 14 hari"}'

# Kembalikan buku (stok otomatis bertambah 1 & tanggal_kembali terisi otomatis)
curl -X PUT http://localhost:8080/api/v1/borrowings/1 \
  -H "Authorization: Bearer <TOKEN_JWT>" \
  -H "Content-Type: application/json" \
  -d '{"status": "dikembalikan", "catatan": "Kondisi baik"}'
```

---

## Testing & Review Database

### 1. Automated Unit & Integration Test (Go)

Menjalankan seluruh test (`internal/router`, `internal/service`, `pkg/jwt`, `pkg/password`, `pkg/openlibrary`, `pkg/crossref`) tanpa membutuhkan koneksi MySQL eksternal:

```bash
go test -v ./...
# Dengan race detector
go test -race -v ./...
# Analisis statis
go vet ./...
```

### 2. Testing Interaktif via Bruno

1. Buka aplikasi **Bruno** → klik **Open Collection** → pilih folder `bruno/` di proyek ini.
2. Di pojok kanan atas, pilih environment **Local** (`baseUrl = http://localhost:8080`).
3. Jalankan **Auth → Register** atau **Auth → Login** — `script:post-response` otomatis menyimpan `{{token}}` untuk semua request ber-autentikasi.

### 3. Testing via Postman / Hoppscotch

1. Import file `docs/postman_collection.json` ke **Postman** atau **Hoppscotch**.
2. Jalankan request **Auth → Register** atau **Login** agar variable `{{token}}` terisi otomatis, lalu jalankan endpoint lainnya.

### 4. Review Database MySQL

Untuk memeriksa langsung 5 tabel, relasi, dan konsistensi stok di MySQL:

```bash
# Lokal
mysql -u root -p perpustakaan_db
# Atau jika memakai Docker Compose
mysql -h 127.0.0.1 -P 3307 -u root -prootpassword perpustakaan_db
```

```sql
SHOW TABLES;

-- Cek relasi gabungan 5 tabel
SELECT
  p.id,
  u.nama AS peminjam,
  b.judul AS buku,
  pn.nama AS penulis,
  k.nama AS kategori,
  b.stok AS sisa_stok,
  p.status,
  p.tanggal_pinjam,
  p.tanggal_kembali
FROM peminjaman p
JOIN pengguna u ON u.id = p.pengguna_id
JOIN buku b ON b.id = p.buku_id
JOIN penulis pn ON pn.id = b.penulis_id
JOIN kategori k ON k.id = b.kategori_id;
```
