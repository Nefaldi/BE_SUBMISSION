package service

import "errors"

var (
	ErrEmailAlreadyExists = errors.New("email sudah terdaftar")
	ErrInvalidCredentials = errors.New("email atau kata sandi salah")
	ErrInvalidInput       = errors.New("input tidak valid")
	ErrNotFound           = errors.New("data tidak ditemukan")
	ErrConflict           = errors.New("terjadi konflik data")
	ErrForbidden          = errors.New("akses ditolak")
	ErrOutOfStock         = errors.New("stok buku habis")
	ErrExternalAPI        = errors.New("API eksternal tidak tersedia")
)
