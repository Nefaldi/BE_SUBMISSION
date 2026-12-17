package dto_test

import (
	"strings"
	"testing"
	"time"

	"library-api/internal/dto"
	"library-api/internal/model"
)

func TestRegisterAndLoginRequestValidate(t *testing.T) {
	reg := dto.RegisterRequest{
		Name:     "  Budi Santoso ",
		Email:    " BUDI@EXAMPLE.COM ",
		Password: "secret123",
	}
	if errs := reg.Validate(); len(errs) != 0 {
		t.Fatalf("expected valid register request, got errors: %v", errs)
	}
	if reg.Name != "Budi Santoso" || reg.Email != "budi@example.com" {
		t.Fatalf("expected trimmed/lowercased fields, got %+v", reg)
	}

	invalidReg := dto.RegisterRequest{Name: "A", Email: "invalid", Password: "123"}
	errs := invalidReg.Validate()
	if errs["nama"] == "" || errs["email"] == "" || errs["kata_sandi"] == "" {
		t.Fatalf("expected nama, email, kata_sandi errors, got: %v", errs)
	}

	login := dto.LoginRequest{Email: "  USER@MAIL.COM ", Password: "ok"}
	if errs := login.Validate(); len(errs) != 0 || login.Email != "user@mail.com" {
		t.Fatalf("unexpected login validate result: errs=%v email=%q", errs, login.Email)
	}
	if errs := (&dto.LoginRequest{}).Validate(); errs["email"] == "" || errs["kata_sandi"] == "" {
		t.Fatalf("expected empty login errors, got: %v", errs)
	}
}

func TestAuthorAndCategoryRequestValidate(t *testing.T) {
	validAuthor := dto.AuthorRequest{Name: "Pramoedya", Nationality: "Indonesia"}
	if errs := validAuthor.Validate(); len(errs) != 0 {
		t.Fatalf("expected valid author, got %v", errs)
	}

	invalidAuthor := dto.AuthorRequest{
		Name:        strings.Repeat("x", 121),
		Nationality: strings.Repeat("y", 81),
	}
	if errs := invalidAuthor.Validate(); errs["nama"] == "" || errs["kewarganegaraan"] == "" {
		t.Fatalf("expected author length errors, got %v", errs)
	}

	if errs := (&dto.CategoryRequest{Name: "Fiksi"}).Validate(); len(errs) != 0 {
		t.Fatalf("expected valid category, got %v", errs)
	}
	if errs := (&dto.CategoryRequest{Name: "A"}).Validate(); errs["nama"] == "" {
		t.Fatalf("expected category nama error, got %v", errs)
	}
}

func TestBookBorrowingAndImportRequestValidate(t *testing.T) {
	validBook := dto.BookRequest{
		Title:         "Clean Code",
		ISBN:          "9780132350884",
		PublishedYear: 2008,
		Stock:         5,
		AuthorID:      1,
		CategoryID:    1,
	}
	if errs := validBook.Validate(); len(errs) != 0 {
		t.Fatalf("expected valid book, got %v", errs)
	}

	invalidBook := dto.BookRequest{
		ISBN:          "123",
		PublishedYear: -1,
		Stock:         -2,
	}
	errs := invalidBook.Validate()
	for _, key := range []string{"judul", "isbn", "tahun_terbit", "stok", "penulis_id", "kategori_id"} {
		if errs[key] == "" {
			t.Fatalf("expected validation error for %s, got %v", key, errs)
		}
	}

	pastBorrow := dto.CreateBorrowingRequest{
		BookID:  0,
		DueDate: time.Now().Add(-time.Hour),
	}
	if errs := pastBorrow.Validate(); errs["buku_id"] == "" || errs["batas_kembali"] == "" {
		t.Fatalf("expected borrowing validation errors, got %v", errs)
	}

	validUpdate := dto.UpdateBorrowingRequest{Status: "  DIKEMBALIKAN "}
	if errs := validUpdate.Validate(); len(errs) != 0 || validUpdate.Status != model.BorrowStatusReturned {
		t.Fatalf("expected valid normalized status, got errs=%v status=%q", errs, validUpdate.Status)
	}
	if errs := (&dto.UpdateBorrowingRequest{Status: "hilang"}).Validate(); errs["status"] == "" {
		t.Fatalf("expected invalid status error, got %v", errs)
	}

	if errs := (&dto.ImportBookRequest{Stock: -1}).Validate(); errs["stok"] == "" {
		t.Fatalf("expected negative stok error, got %v", errs)
	}
}
