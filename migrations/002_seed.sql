-- ============================================================================
-- API Perpustakaan - Data Awal (Seed) untuk Demo & Testing
-- Idempotent: aman dijalankan berulang kali tanpa membuat data duplikat.
-- ============================================================================

USE perpustakaan_db;

-- 1. Kategori awal
INSERT IGNORE INTO kategori (nama, deskripsi) VALUES
    ('Fiksi Sejarah', 'Novel dan karya fiksi berlatar peristiwa sejarah'),
    ('Sastra Indonesia', 'Karya sastra klasik dan modern penulis Indonesia'),
    ('Pemrograman', 'Buku teknik pemrograman, arsitektur perangkat lunak, dan basis data'),
    ('Fiksi Ilmiah', 'Cerita fiksi bertema sains, teknologi, dan masa depan'),
    ('Pengembangan Diri', 'Buku seputar kebiasaan, produktivitas, dan pola pikir');

-- 2. Penulis awal (pakai WHERE NOT EXISTS karena kolom nama tidak UNIQUE)
INSERT INTO penulis (nama, biografi, kewarganegaraan)
SELECT 'Pramoedya Ananta Toer', 'Sastrawan Indonesia penulis Tetralogi Buru.', 'Indonesia'
FROM DUAL
WHERE NOT EXISTS (SELECT 1 FROM penulis WHERE nama = 'Pramoedya Ananta Toer');

INSERT INTO penulis (nama, biografi, kewarganegaraan)
SELECT 'Andrea Hirata', 'Penulis novel Indonesia yang dikenal lewat Laskar Pelangi.', 'Indonesia'
FROM DUAL
WHERE NOT EXISTS (SELECT 1 FROM penulis WHERE nama = 'Andrea Hirata');

INSERT INTO penulis (nama, biografi, kewarganegaraan)
SELECT 'Leila S. Chudori', 'Jurnalis dan novelis Indonesia penulis Pulang dan Laut Bercerita.', 'Indonesia'
FROM DUAL
WHERE NOT EXISTS (SELECT 1 FROM penulis WHERE nama = 'Leila S. Chudori');

INSERT INTO penulis (nama, biografi, kewarganegaraan)
SELECT 'Robert C. Martin', 'Insinyur perangkat lunak dan penulis buku Clean Code serta Clean Architecture.', 'Amerika Serikat'
FROM DUAL
WHERE NOT EXISTS (SELECT 1 FROM penulis WHERE nama = 'Robert C. Martin');

INSERT INTO penulis (nama, biografi, kewarganegaraan)
SELECT 'Alan A. A. Donovan', 'Penulis The Go Programming Language bersama Brian W. Kernighan.', 'Amerika Serikat'
FROM DUAL
WHERE NOT EXISTS (SELECT 1 FROM penulis WHERE nama = 'Alan A. A. Donovan');

-- 3. Buku awal (lookup relasi berdasarkan nama agar tidak bergantung pada ID statis)
INSERT IGNORE INTO buku (judul, isbn, tahun_terbit, stok, penulis_id, kategori_id)
SELECT
    'Bumi Manusia',
    '9789799731234',
    1980,
    5,
    (SELECT id FROM penulis WHERE nama = 'Pramoedya Ananta Toer' LIMIT 1),
    (SELECT id FROM kategori WHERE nama = 'Fiksi Sejarah' LIMIT 1);

INSERT IGNORE INTO buku (judul, isbn, tahun_terbit, stok, penulis_id, kategori_id)
SELECT
    'Anak Semua Bangsa',
    '9789799731241',
    1981,
    4,
    (SELECT id FROM penulis WHERE nama = 'Pramoedya Ananta Toer' LIMIT 1),
    (SELECT id FROM kategori WHERE nama = 'Fiksi Sejarah' LIMIT 1);

INSERT IGNORE INTO buku (judul, isbn, tahun_terbit, stok, penulis_id, kategori_id)
SELECT
    'Laskar Pelangi',
    '9789793062792',
    2005,
    6,
    (SELECT id FROM penulis WHERE nama = 'Andrea Hirata' LIMIT 1),
    (SELECT id FROM kategori WHERE nama = 'Sastra Indonesia' LIMIT 1);

INSERT IGNORE INTO buku (judul, isbn, tahun_terbit, stok, penulis_id, kategori_id)
SELECT
    'Laut Bercerita',
    '9786024246945',
    2017,
    5,
    (SELECT id FROM penulis WHERE nama = 'Leila S. Chudori' LIMIT 1),
    (SELECT id FROM kategori WHERE nama = 'Fiksi Sejarah' LIMIT 1);

INSERT IGNORE INTO buku (judul, isbn, tahun_terbit, stok, penulis_id, kategori_id)
SELECT
    'Clean Code',
    '9780132350884',
    2008,
    7,
    (SELECT id FROM penulis WHERE nama = 'Robert C. Martin' LIMIT 1),
    (SELECT id FROM kategori WHERE nama = 'Pemrograman' LIMIT 1);

INSERT IGNORE INTO buku (judul, isbn, tahun_terbit, stok, penulis_id, kategori_id)
SELECT
    'The Go Programming Language',
    '9780134190440',
    2015,
    4,
    (SELECT id FROM penulis WHERE nama = 'Alan A. A. Donovan' LIMIT 1),
    (SELECT id FROM kategori WHERE nama = 'Pemrograman' LIMIT 1);
