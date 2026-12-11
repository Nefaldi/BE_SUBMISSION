package dto

import (
	"strings"
	"time"

	"library-api/internal/model"
)

// Author DTOs
type AuthorRequest struct {
	Name        string `json:"name"`
	Bio         string `json:"bio"`
	Nationality string `json:"nationality"`
}

func (r *AuthorRequest) Validate() map[string]string {
	errs := make(map[string]string)

	r.Name = strings.TrimSpace(r.Name)
	r.Bio = strings.TrimSpace(r.Bio)
	r.Nationality = strings.TrimSpace(r.Nationality)

	if len(r.Name) < 2 {
		errs["name"] = "name must be at least 2 characters"
	} else if len(r.Name) > 120 {
		errs["name"] = "name must be at most 120 characters"
	}
	if len(r.Nationality) > 80 {
		errs["nationality"] = "nationality must be at most 80 characters"
	}

	return errs
}

// Category DTOs
type CategoryRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (r *CategoryRequest) Validate() map[string]string {
	errs := make(map[string]string)

	r.Name = strings.TrimSpace(r.Name)
	r.Description = strings.TrimSpace(r.Description)

	if len(r.Name) < 2 {
		errs["name"] = "name must be at least 2 characters"
	} else if len(r.Name) > 100 {
		errs["name"] = "name must be at most 100 characters"
	}

	return errs
}

// Book DTOs
type BookRequest struct {
	Title         string `json:"title"`
	ISBN          string `json:"isbn"`
	PublishedYear int    `json:"published_year"`
	Stock         int    `json:"stock"`
	AuthorID      uint   `json:"author_id"`
	CategoryID    uint   `json:"category_id"`
}

func (r *BookRequest) Validate() map[string]string {
	errs := make(map[string]string)

	r.Title = strings.TrimSpace(r.Title)
	r.ISBN = strings.TrimSpace(r.ISBN)

	if len(r.Title) < 1 {
		errs["title"] = "title is required"
	} else if len(r.Title) > 200 {
		errs["title"] = "title must be at most 200 characters"
	}
	if len(r.ISBN) < 5 {
		errs["isbn"] = "isbn must be at least 5 characters"
	} else if len(r.ISBN) > 30 {
		errs["isbn"] = "isbn must be at most 30 characters"
	}
	if r.PublishedYear < 0 || r.PublishedYear > time.Now().Year()+1 {
		errs["published_year"] = "published_year is out of valid range"
	}
	if r.Stock < 0 {
		errs["stock"] = "stock cannot be negative"
	}
	if r.AuthorID == 0 {
		errs["author_id"] = "author_id is required"
	}
	if r.CategoryID == 0 {
		errs["category_id"] = "category_id is required"
	}

	return errs
}

// Borrowing DTOs
type CreateBorrowingRequest struct {
	BookID  uint      `json:"book_id"`
	DueDate time.Time `json:"due_date"`
	Notes   string    `json:"notes"`
}

func (r *CreateBorrowingRequest) Validate() map[string]string {
	errs := make(map[string]string)

	r.Notes = strings.TrimSpace(r.Notes)

	if r.BookID == 0 {
		errs["book_id"] = "book_id is required"
	}
	if !r.DueDate.IsZero() && !r.DueDate.After(time.Now()) {
		errs["due_date"] = "due_date must be in the future"
	}

	return errs
}

type UpdateBorrowingRequest struct {
	Status     string     `json:"status"`
	DueDate    *time.Time `json:"due_date"`
	ReturnedAt *time.Time `json:"returned_at"`
	Notes      *string    `json:"notes"`
}

func (r *UpdateBorrowingRequest) Validate() map[string]string {
	errs := make(map[string]string)

	r.Status = strings.TrimSpace(strings.ToLower(r.Status))

	if r.Status != "" {
		switch r.Status {
		case model.BorrowStatusBorrowed, model.BorrowStatusReturned, model.BorrowStatusOverdue:
		default:
			errs["status"] = "status must be one of: borrowed, returned, overdue"
		}
	}

	return errs
}

// Open Library Import DTO
type ImportBookRequest struct {
	Stock int `json:"stock"`
}

func (r *ImportBookRequest) Validate() map[string]string {
	errs := make(map[string]string)
	if r.Stock < 0 {
		errs["stock"] = "stock cannot be negative"
	}
	return errs
}
