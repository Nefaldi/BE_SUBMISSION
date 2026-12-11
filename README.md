# Library API (Perpustakaan) — Golang Backend

Backend REST API Perpustakaan lengkap menggunakan **Golang**, **Chi v5**, **MySQL + GORM**, **JWT Authentication**, dan integrasi **Open Library Public API** dengan arsitektur **Clean Architecture**.

## Tech Stack

- **Language**: Go
- **Router**: `github.com/go-chi/chi/v5` + `github.com/go-chi/cors`
- **Database**: MySQL (`gorm.io/gorm` + `gorm.io/driver/mysql`)
- **Authentication**: JWT (`github.com/golang-jwt/jwt/v5`) + `bcrypt`
- **Public API**: Open Library API (`https://openlibrary.org`)
- **Testing**: `go test`, **Bruno** (`bruno/`), serta Postman / Hoppscotch (`docs/postman_collection.json`)

## Fitur Utama

- **Authentication (JWT)**: Register, Login, dan Get Profile (`/me`) dengan hashing password `bcrypt` & role (`admin`, `member`).
- **Full CRUD 5 Tabel**: `users`, `authors`, `categories`, `books` (dengan filter `search`, `author_id`, `category_id`), dan `borrowings`.
- **Manajemen Stok Transaksional**: Meminjam buku otomatis mengurangi stok secara atomic dalam transaksi MySQL; mengembalikan buku (`status: "returned"`) atau menghapus peminjaman aktif otomatis mengembalikan stok.
- **Kontrol Akses Peminjaman**: `member` hanya dapat melihat/mengubah/menghapus peminjaman miliknya sendiri, sedangkan `admin` dapat mengakses semua data peminjaman.
- **Integrasi Open Library**: Cari buku, lookup detail berdasarkan ISBN, dan impor buku langsung ke MySQL (otomatis *find-or-create* Author & Category).

## Struktur Proyek (Clean Architecture)

```text
.
├── cmd/api/main.go               # Entry point, Dependency Injection, graceful shutdown
├── internal/
│   ├── config/                   # Loader konfigurasi dari .env
│   ├── database/                 # Koneksi GORM MySQL & AutoMigrate
│   ├── model/                    # 5 model tabel (users, authors, categories, books, borrowings)
│   ├── dto/                      # Request/response payload & validasi input
│   ├── repository/               # Akses database MySQL GORM (interface + transaksi)
│   ├── service/                  # Business logic & validasi relasi
│   ├── handler/                  # HTTP handler Chi & pemetaan error terpusat
│   ├── middleware/               # JWT Auth & RequireRole middleware
│   └── router/                   # Registrasi semua route Chi v5
├── pkg/
│   ├── jwt/                      # Helper generate & validate JWT
│   ├── openlibrary/              # HTTP client Open Library Public API
│   ├── password/                 # Helper bcrypt hash & verify
│   └── response/                 # Standard JSON response & decoder
├── bruno/                        # Koleksi Bruno siap buka (environments/Local.bru + semua endpoint .bru)
├── migrations/001_init.sql       # Skema SQL MySQL lengkap untuk 5 tabel
├── docs/postman_collection.json  # Collection siap import ke Postman / Hoppscotch
├── .env.example                  # Template environment variable
└── Makefile                      # Shortcut run, build, test, migrate
```

## Cara Setup & Menjalankan

### 1. Siapkan Database MySQL

Jalankan skema SQL untuk membuat database `library_db` beserta 5 tabelnya:

```bash
mysql -u root -p < migrations/001_init.sql
```

*(Opsional: Jika `DB_AUTO_MIGRATE=true` di `.env`, GORM otomatis menyinkronkan tabel saat server dijalankan — pastikan database `library_db` sudah dibuat terlebih dahulu.)*

### 2. Konfigurasi Environment

Edit file `.env` (template tersedia di `.env.example`) sesuai kredensial MySQL lokal:

```env
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=password_mysql_kamu
DB_NAME=library_db
JWT_SECRET=ganti-dengan-secret-panjang-dan-acak
```

### 3. Jalankan Server

```bash
go run ./cmd/api
# atau
make run
```

Server berjalan di `http://localhost:8080`.

### 4. Jalankan Unit & Integration Test

```bash
go test -v ./...
```

### 5. Testing di Bruno (atau Postman / Hoppscotch)

**Menggunakan Bruno:**
1. Buka aplikasi **Bruno** → klik **Open Collection** → pilih folder `bruno/` di proyek ini.
2. Di pojok kanan atas Bruno, pilih environment **Local** (`http://localhost:8080`).
3. Jalankan `Auth / Register` atau `Auth / Login` — post-response script otomatis mengisi `{{token}}` untuk semua endpoint yang butuh Bearer JWT.

*(Atau import `docs/postman_collection.json` jika memakai Postman / Hoppscotch.)*

## Daftar Endpoint

| Resource | Method & Path | Auth | Keterangan |
|---|---|---|---|
| Health | `GET /health` | Public | Cek status server |
| Auth | `POST /api/v1/auth/register` | Public | Daftar akun baru |
| Auth | `POST /api/v1/auth/login` | Public | Login & dapatkan JWT |
| Auth | `GET /api/v1/auth/me` | JWT | Lihat profil user login |
| Authors | `GET /api/v1/authors`, `GET /api/v1/authors/{id}` | Public | List & detail penulis |
| Authors | `POST /api/v1/authors`, `PUT /{id}`, `DELETE /{id}` | JWT | Tambah, ubah, hapus penulis |
| Categories | `GET /api/v1/categories`, `GET /api/v1/categories/{id}` | Public | List & detail kategori |
| Categories | `POST /api/v1/categories`, `PUT /{id}`, `DELETE /{id}` | JWT | Tambah, ubah, hapus kategori |
| Books | `GET /api/v1/books`, `GET /api/v1/books/{id}` | Public | List (filter `search`, `author_id`, `category_id`) & detail buku |
| Books | `POST /api/v1/books`, `PUT /{id}`, `DELETE /{id}` | JWT | Tambah, ubah, hapus buku |
| Borrowings | `GET /api/v1/borrowings`, `GET /api/v1/borrowings/{id}` | JWT | List & detail peminjaman |
| Borrowings | `POST /api/v1/borrowings` | JWT | Pinjam buku (stok -1) |
| Borrowings | `PUT /api/v1/borrowings/{id}` | JWT | Update/kembalikan buku (`status: returned` → stok +1) |
| Borrowings | `DELETE /api/v1/borrowings/{id}` | JWT | Hapus peminjaman (stok +1 jika belum kembali) |
| Open Library | `GET /api/v1/openlibrary/search?q=...&limit=10&page=1` | Public | Cari buku dari Open Library |
| Open Library | `GET /api/v1/openlibrary/isbn/{isbn}` | Public | Lookup detail buku via ISBN |
| Open Library | `POST /api/v1/openlibrary/import/{isbn}` | JWT | Impor buku dari Open Library ke MySQL |
