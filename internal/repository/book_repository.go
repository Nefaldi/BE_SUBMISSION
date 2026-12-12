package repository

import (
	"context"
	"strings"

	"library-api/internal/model"

	"gorm.io/gorm"
)

type BookFilter struct {
	Search     string
	AuthorID   uint
	CategoryID uint
}

type BookRepository interface {
	FindAll(ctx context.Context, filter BookFilter) ([]model.Book, error)
	FindByID(ctx context.Context, id uint) (*model.Book, error)
	FindByISBN(ctx context.Context, isbn string) (*model.Book, error)
	Create(ctx context.Context, book *model.Book) error
	Update(ctx context.Context, book *model.Book) error
	Delete(ctx context.Context, id uint) error
}

type bookRepository struct {
	db *gorm.DB
}

func NewBookRepository(db *gorm.DB) BookRepository {
	return &bookRepository{db: db}
}

func (r *bookRepository) FindAll(ctx context.Context, filter BookFilter) ([]model.Book, error) {
	q := r.db.WithContext(ctx).Preload("Author").Preload("Category")

	if search := strings.TrimSpace(filter.Search); search != "" {
		like := "%" + strings.ToLower(search) + "%"
		q = q.Where("LOWER(judul) LIKE ? OR LOWER(isbn) LIKE ?", like, like)
	}
	if filter.AuthorID > 0 {
		q = q.Where("penulis_id = ?", filter.AuthorID)
	}
	if filter.CategoryID > 0 {
		q = q.Where("kategori_id = ?", filter.CategoryID)
	}

	var books []model.Book
	if err := q.Order("id DESC").Find(&books).Error; err != nil {
		return nil, translateError(err)
	}
	return books, nil
}

func (r *bookRepository) FindByID(ctx context.Context, id uint) (*model.Book, error) {
	var book model.Book
	err := r.db.WithContext(ctx).
		Preload("Author").
		Preload("Category").
		First(&book, id).Error
	if err != nil {
		return nil, translateError(err)
	}
	return &book, nil
}

func (r *bookRepository) FindByISBN(ctx context.Context, isbn string) (*model.Book, error) {
	var book model.Book
	err := r.db.WithContext(ctx).
		Preload("Author").
		Preload("Category").
		Where("isbn = ?", isbn).
		First(&book).Error
	if err != nil {
		return nil, translateError(err)
	}
	return &book, nil
}

func (r *bookRepository) Create(ctx context.Context, book *model.Book) error {
	if err := r.db.WithContext(ctx).Create(book).Error; err != nil {
		return translateError(err)
	}
	return translateError(
		r.db.WithContext(ctx).Preload("Author").Preload("Category").First(book, book.ID).Error,
	)
}

func (r *bookRepository) Update(ctx context.Context, book *model.Book) error {
	if err := r.db.WithContext(ctx).Omit("Author", "Category").Save(book).Error; err != nil {
		return translateError(err)
	}
	return translateError(
		r.db.WithContext(ctx).Preload("Author").Preload("Category").First(book, book.ID).Error,
	)
}

func (r *bookRepository) Delete(ctx context.Context, id uint) error {
	res := r.db.WithContext(ctx).Delete(&model.Book{}, id)
	if res.Error != nil {
		return translateError(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
