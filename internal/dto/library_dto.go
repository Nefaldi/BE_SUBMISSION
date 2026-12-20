package dto

import (
	"strings"
	"time"

	"library-api/internal/model"
)

// Author (Penulis) DTOs
type AuthorRequest struct {
	Name        string `json:"nama"`
	Bio         string `json:"biografi"`
	Nationality string `json:"kewarganegaraan"`
}

func (r *AuthorRequest) Validate() map[string]string {
	errs := make(map[string]string)

	r.Name = strings.TrimSpace(r.Name)
	r.Bio = strings.TrimSpace(r.Bio)
	r.Nationality = strings.TrimSpace(r.Nationality)

	if len(r.Name) < 2 {
		errs["nama"] = "nama minimal 2 karakter"
	} else if len(r.Name) > 120 {
		errs["nama"] = "nama maksimal 120 karakter"
	}
	if len(r.Nationality) > 80 {
		errs["kewarganegaraan"] = "kewarganegaraan maksimal 80 karakter"
	}

	return errs
}

// Category (Kategori) DTOs
type CategoryRequest struct {
	Name        string `json:"nama"`
	Description string `json:"deskripsi"`
}

func (r *CategoryRequest) Validate() map[string]string {
	errs := make(map[string]string)

	r.Name = strings.TrimSpace(r.Name)
	r.Description = strings.TrimSpace(r.Description)

	if len(r.Name) < 2 {
		errs["nama"] = "nama minimal 2 karakter"
	} else if len(r.Name) > 100 {
		errs["nama"] = "nama maksimal 100 karakter"
	}

	return errs
}

// Book (Buku) DTOs
type BookRequest struct {
	Title         string `json:"judul"`
	ISBN          string `json:"isbn"`
	PublishedYear int    `json:"tahun_terbit"`
	Stock         int    `json:"stok"`
	AuthorID      uint   `json:"penulis_id"`
	CategoryID    uint   `json:"kategori_id"`
}

func (r *BookRequest) Validate() map[string]string {
	errs := make(map[string]string)

	r.Title = strings.TrimSpace(r.Title)
	r.ISBN = strings.TrimSpace(r.ISBN)

	if len(r.Title) < 1 {
		errs["judul"] = "judul wajib diisi"
	} else if len(r.Title) > 200 {
		errs["judul"] = "judul maksimal 200 karakter"
	}
	if len(r.ISBN) < 5 {
		errs["isbn"] = "isbn minimal 5 karakter"
	} else if len(r.ISBN) > 30 {
		errs["isbn"] = "isbn maksimal 30 karakter"
	}
	if r.PublishedYear < 0 || r.PublishedYear > time.Now().Year()+1 {
		errs["tahun_terbit"] = "tahun_terbit berada di luar rentang yang valid"
	}
	if r.Stock < 0 {
		errs["stok"] = "stok tidak boleh negatif"
	}
	if r.AuthorID == 0 {
		errs["penulis_id"] = "penulis_id wajib diisi"
	}
	if r.CategoryID == 0 {
		errs["kategori_id"] = "kategori_id wajib diisi"
	}

	return errs
}

// Borrowing (Peminjaman) DTOs
type CreateBorrowingRequest struct {
	BookID  uint      `json:"buku_id"`
	DueDate time.Time `json:"batas_kembali"`
	Notes   string    `json:"catatan"`
}

func (r *CreateBorrowingRequest) Validate() map[string]string {
	errs := make(map[string]string)

	r.Notes = strings.TrimSpace(r.Notes)

	if r.BookID == 0 {
		errs["buku_id"] = "buku_id wajib diisi"
	}
	if !r.DueDate.IsZero() && !r.DueDate.After(time.Now()) {
		errs["batas_kembali"] = "batas_kembali harus berada di masa mendatang"
	}

	return errs
}

type UpdateBorrowingRequest struct {
	Status     string     `json:"status"`
	DueDate    *time.Time `json:"batas_kembali"`
	ReturnedAt *time.Time `json:"tanggal_kembali"`
	Notes      *string    `json:"catatan"`
}

func (r *UpdateBorrowingRequest) Validate() map[string]string {
	errs := make(map[string]string)

	r.Status = strings.TrimSpace(strings.ToLower(r.Status))

	if r.Status != "" {
		switch r.Status {
		case model.BorrowStatusBorrowed, model.BorrowStatusReturned, model.BorrowStatusOverdue:
		default:
			errs["status"] = "status harus salah satu dari: dipinjam, dikembalikan, terlambat"
		}
	}

	return errs
}

// Open Library Import DTO
type ImportBookRequest struct {
	Stock int `json:"stok"`
}

func (r *ImportBookRequest) Validate() map[string]string {
	errs := make(map[string]string)
	if r.Stock < 0 {
		errs["stok"] = "stok tidak boleh negatif"
	}
	return errs
}
