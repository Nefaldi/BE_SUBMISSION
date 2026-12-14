# API Perpustakaan — Golang Backend

Backend REST API Perpustakaan lengkap menggunakan **Golang**, **Chi v5**, **MySQL + GORM**, **JWT Authentication**, serta integrasi **Open Library** & **Crossref Public API** dengan arsitektur **Clean Architecture**. Seluruh nama tabel, kolom database, dan field JSON menggunakan **Bahasa Indonesia**.

## Tech Stack

- **Language**: Go
- **Router**: `github.com/go-chi/chi/v5` + `github.com/go-chi/cors`
- **Database**: MySQL (`gorm.io/gorm` + `gorm.io/driver/mysql`)
- **Authentication**: JWT (`github.com/golang-jwt/jwt/v5`) + `bcrypt`
- **Public API**: Open Library API (`https://openlibrary.org`) & Crossref API (`https://api.crossref.org`)
- **Container**: Docker & Docker Compose (`Dockerfile`, `docker-compose.yml`)
- **Testing**: `go test`, **Bruno** (`bruno/`), serta Postman / Hoppscotch (`docs/postman_collection.json`)

## Fitur Utama

- **Authentication (JWT)**: Register, Login, dan Get Profile (`/me`) dengan hashing password `bcrypt` & peran (`admin`, `anggota`).
- **Full CRUD 5 Tabel**: `pengguna`, `penulis`, `kategori`, `buku` (dengan filter `cari`, `penulis_id`, `kategori_id`), dan `peminjaman`.
- **Manajemen Stok Transaksional**: Meminjam buku otomatis mengurangi `stok` secara atomic dalam transaksi MySQL; mengembalikan buku (`status: "dikembalikan"`) atau menghapus peminjaman aktif otomatis mengembalikan `stok`.
- **Kontrol Akses Peminjaman**: `anggota` hanya dapat melihat/mengubah/menghapus peminjaman miliknya sendiri, sedangkan `admin` dapat mengakses semua data peminjaman.
- **Integrasi Open Library & Crossref**: Cari buku/karya ilmiah, lookup detail berdasarkan ISBN/DOI, dan impor langsung ke MySQL (otomatis *find-or-create* `penulis` & `kategori`).

## Skema Database (`perpustakaan_db`)

| Tabel | Kolom Utama | Relasi / Constraint |
|---|---|---|
| `pengguna` | `id`, `nama`, `email`, `kata_sandi_hash`, `peran` (`admin`/`anggota`), `dibuat_pada`, `diperbarui_pada` | `UNIQUE(email)` |
| `penulis` | `id`, `nama`, `biografi`, `kewarganegaraan`, `dibuat_pada`, `diperbarui_pada` | `INDEX(nama)` |
| `kategori` | `id`, `nama`, `deskripsi`, `dibuat_pada`, `diperbarui_pada` | `UNIQUE(nama)` |
| `buku` | `id`, `judul`, `isbn`, `tahun_terbit`, `stok`, `penulis_id`, `kategori_id`, `dibuat_pada`, `diperbarui_pada` | `UNIQUE(isbn)`, FK → `penulis(id)` & `kategori(id)` |
| `peminjaman` | `id`, `pengguna_id`, `buku_id`, `tanggal_pinjam`, `batas_kembali`, `tanggal_kembali`, `status` (`dipinjam`/`dikembalikan`/`terlambat`), `catatan`, `dibuat_pada`, `diperbarui_pada` | FK → `pengguna(id)` & `buku(id)` |

## Cara Setup & Menjalankan

### 1. Siapkan Database MySQL

Jalankan skema SQL untuk membuat database `perpustakaan_db` beserta 5 tabelnya:

```bash
mysql -u root -p < migrations/001_init.sql
```

*(Opsional: Jika `DB_AUTO_MIGRATE=true` di `.env`, GORM otomatis menyinkronkan tabel saat server dijalankan — pastikan database `perpustakaan_db` sudah dibuat terlebih dahulu.)*

### 2. Konfigurasi Environment

Edit file `.env` (template tersedia di `.env.example`) sesuai kredensial MySQL lokal:

```env
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=password_mysql_kamu
DB_NAME=perpustakaan_db
JWT_SECRET=ganti-dengan-secret-panjang-dan-acak
```

### 3. Jalankan Server

**Opsi A — Lokal (langsung pakai Go & MySQL lokal):**
```bash
go run ./cmd/api
# atau
make run
```

**Opsi B — Pakai Docker Compose (otomatis jalankan API Go + MySQL 8.0):**
```bash
docker compose up --build -d
# atau
make docker-up
```
- API berjalan di `http://localhost:8080`
- MySQL container dapat diakses dari host di port `3307` (`mysql -h 127.0.0.1 -P 3307 -u root -prootpassword perpustakaan_db`) agar tidak bentrok dengan MySQL lokal di port `3306`.
- Lihat log: `docker compose logs -f api` (`make docker-logs`), hentikan: `docker compose down` (`make docker-down`).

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
| Auth | `POST /api/v1/auth/register` | Public | Daftar akun baru (`nama`, `email`, `kata_sandi`) |
| Auth | `POST /api/v1/auth/login` | Public | Login & dapatkan JWT (`email`, `kata_sandi`) |
| Auth | `GET /api/v1/auth/me` | JWT | Lihat profil pengguna login |
| Penulis | `GET /api/v1/authors`, `GET /api/v1/authors/{id}` | Public | List & detail penulis |
| Penulis | `POST /api/v1/authors`, `PUT /{id}`, `DELETE /{id}` | JWT | Tambah, ubah, hapus penulis |
| Kategori | `GET /api/v1/categories`, `GET /api/v1/categories/{id}` | Public | List & detail kategori |
| Kategori | `POST /api/v1/categories`, `PUT /{id}`, `DELETE /{id}` | JWT | Tambah, ubah, hapus kategori |
| Buku | `GET /api/v1/books`, `GET /api/v1/books/{id}` | Public | List (filter `cari`, `penulis_id`, `kategori_id`) & detail buku |
| Buku | `POST /api/v1/books`, `PUT /{id}`, `DELETE /{id}` | JWT | Tambah, ubah, hapus buku |
| Peminjaman | `GET /api/v1/borrowings`, `GET /api/v1/borrowings/{id}` | JWT | List & detail peminjaman |
| Peminjaman | `POST /api/v1/borrowings` | JWT | Pinjam buku (`buku_id` → `stok` -1) |
| Peminjaman | `PUT /api/v1/borrowings/{id}` | JWT | Update/kembalikan buku (`status: "dikembalikan"` → `stok` +1) |
| Peminjaman | `DELETE /api/v1/borrowings/{id}` | JWT | Hapus peminjaman (`stok` +1 jika belum dikembalikan) |
| Open Library | `GET /api/v1/openlibrary/search?q=...&limit=10&page=1` | Public | Cari buku dari Open Library |
| Open Library | `GET /api/v1/openlibrary/isbn/{isbn}` | Public | Lookup detail buku via ISBN |
| Open Library | `POST /api/v1/openlibrary/import/{isbn}` | JWT | Impor buku dari Open Library ke MySQL (`stok`) |
| Crossref | `GET /api/v1/crossref/search?q=...&tipe=book&limit=10&page=1` | Public | Cari karya/buku ilmiah dari Crossref (`tipe` opsional) |
| Crossref | `GET /api/v1/crossref/works/{doi}` | Public | Lookup detail karya via DOI (mendukung `/` di dalam DOI) |
| Crossref | `POST /api/v1/crossref/import/{doi}` | JWT | Impor karya/buku dari Crossref ke MySQL (`stok`) |
