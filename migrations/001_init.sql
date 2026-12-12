-- ============================================================================
-- API Perpustakaan - Skema Awal MySQL (5 Tabel)
-- Tabel: pengguna, penulis, kategori, buku, peminjaman
-- ============================================================================

CREATE DATABASE IF NOT EXISTS perpustakaan_db
    CHARACTER SET utf8mb4
    COLLATE utf8mb4_unicode_ci;

USE perpustakaan_db;

-- 1. Tabel pengguna (Autentikasi & Peran)
CREATE TABLE IF NOT EXISTS pengguna (
    id              BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    nama            VARCHAR(100) NOT NULL,
    email           VARCHAR(150) NOT NULL,
    kata_sandi_hash VARCHAR(255) NOT NULL,
    peran           ENUM('admin', 'anggota') NOT NULL DEFAULT 'anggota',
    dibuat_pada     DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    diperbarui_pada DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    UNIQUE KEY uq_pengguna_email (email)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 2. Tabel penulis
CREATE TABLE IF NOT EXISTS penulis (
    id              BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    nama            VARCHAR(120) NOT NULL,
    biografi        TEXT NULL,
    kewarganegaraan VARCHAR(80) NULL,
    dibuat_pada     DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    diperbarui_pada DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    INDEX idx_penulis_nama (nama)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 3. Tabel kategori
CREATE TABLE IF NOT EXISTS kategori (
    id              BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    nama            VARCHAR(100) NOT NULL,
    deskripsi       TEXT NULL,
    dibuat_pada     DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    diperbarui_pada DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    UNIQUE KEY uq_kategori_nama (nama)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 4. Tabel buku (relasi ke penulis & kategori)
CREATE TABLE IF NOT EXISTS buku (
    id              BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    judul           VARCHAR(200) NOT NULL,
    isbn            VARCHAR(30) NOT NULL,
    tahun_terbit    INT NULL,
    stok            INT NOT NULL DEFAULT 0,
    penulis_id      BIGINT UNSIGNED NOT NULL,
    kategori_id     BIGINT UNSIGNED NOT NULL,
    dibuat_pada     DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    diperbarui_pada DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    UNIQUE KEY uq_buku_isbn (isbn),
    INDEX idx_buku_judul (judul),
    INDEX idx_buku_penulis_id (penulis_id),
    INDEX idx_buku_kategori_id (kategori_id),
    CONSTRAINT fk_buku_penulis
        FOREIGN KEY (penulis_id) REFERENCES penulis (id)
        ON UPDATE CASCADE ON DELETE RESTRICT,
    CONSTRAINT fk_buku_kategori
        FOREIGN KEY (kategori_id) REFERENCES kategori (id)
        ON UPDATE CASCADE ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 5. Tabel peminjaman (relasi ke pengguna & buku)
CREATE TABLE IF NOT EXISTS peminjaman (
    id              BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    pengguna_id     BIGINT UNSIGNED NOT NULL,
    buku_id         BIGINT UNSIGNED NOT NULL,
    tanggal_pinjam  DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    batas_kembali   DATETIME(3) NOT NULL,
    tanggal_kembali DATETIME(3) NULL,
    status          ENUM('dipinjam', 'dikembalikan', 'terlambat') NOT NULL DEFAULT 'dipinjam',
    catatan         TEXT NULL,
    dibuat_pada     DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    diperbarui_pada DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    INDEX idx_peminjaman_pengguna_id (pengguna_id),
    INDEX idx_peminjaman_buku_id (buku_id),
    INDEX idx_peminjaman_status (status),
    CONSTRAINT fk_peminjaman_pengguna
        FOREIGN KEY (pengguna_id) REFERENCES pengguna (id)
        ON UPDATE CASCADE ON DELETE RESTRICT,
    CONSTRAINT fk_peminjaman_buku
        FOREIGN KEY (buku_id) REFERENCES buku (id)
        ON UPDATE CASCADE ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
