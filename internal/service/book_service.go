package service

import (
	"context"
	"errors"
	"fmt"

	"library-api/internal/dto"
	"library-api/internal/model"
	"library-api/internal/repository"
)

type BookService interface {
	List(ctx context.Context, filter repository.BookFilter) ([]model.Book, error)
	GetByID(ctx context.Context, id uint) (*model.Book, error)
	Create(ctx context.Context, req dto.BookRequest) (*model.Book, error)
	Update(ctx context.Context, id uint, req dto.BookRequest) (*model.Book, error)
	Delete(ctx context.Context, id uint) error
}

type bookService struct {
	bookRepo     repository.BookRepository
	authorRepo   repository.AuthorRepository
	categoryRepo repository.CategoryRepository
}

func NewBookService(
	bookRepo repository.BookRepository,
	authorRepo repository.AuthorRepository,
	categoryRepo repository.CategoryRepository,
) BookService {
	return &bookService{
		bookRepo:     bookRepo,
		authorRepo:   authorRepo,
		categoryRepo: categoryRepo,
	}
}

func (s *bookService) List(ctx context.Context, filter repository.BookFilter) ([]model.Book, error) {
	books, err := s.bookRepo.FindAll(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list books: %w", err)
	}
	return books, nil
}

func (s *bookService) GetByID(ctx context.Context, id uint) (*model.Book, error) {
	book, err := s.bookRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, fmt.Errorf("%w: buku tidak ditemukan", ErrNotFound)
		}
		return nil, fmt.Errorf("get book: %w", err)
	}
	return book, nil
}

func (s *bookService) Create(ctx context.Context, req dto.BookRequest) (*model.Book, error) {
	if err := s.verifyRelations(ctx, req.AuthorID, req.CategoryID); err != nil {
		return nil, err
	}

	book := &model.Book{
		Title:         req.Title,
		ISBN:          req.ISBN,
		PublishedYear: req.PublishedYear,
		Stock:         req.Stock,
		AuthorID:      req.AuthorID,
		CategoryID:    req.CategoryID,
	}

	if err := s.bookRepo.Create(ctx, book); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return nil, fmt.Errorf("%w: buku dengan ISBN tersebut sudah terdaftar", ErrConflict)
		}
		return nil, fmt.Errorf("create book: %w", err)
	}
	return book, nil
}

func (s *bookService) Update(ctx context.Context, id uint, req dto.BookRequest) (*model.Book, error) {
	book, err := s.bookRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, fmt.Errorf("%w: buku tidak ditemukan", ErrNotFound)
		}
		return nil, fmt.Errorf("find book: %w", err)
	}

	if err := s.verifyRelations(ctx, req.AuthorID, req.CategoryID); err != nil {
		return nil, err
	}

	book.Title = req.Title
	book.ISBN = req.ISBN
	book.PublishedYear = req.PublishedYear
	book.Stock = req.Stock
	book.AuthorID = req.AuthorID
	book.CategoryID = req.CategoryID

	if err := s.bookRepo.Update(ctx, book); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return nil, fmt.Errorf("%w: buku dengan ISBN tersebut sudah terdaftar", ErrConflict)
		}
		return nil, fmt.Errorf("update book: %w", err)
	}
	return book, nil
}

func (s *bookService) Delete(ctx context.Context, id uint) error {
	if err := s.bookRepo.Delete(ctx, id); err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return fmt.Errorf("%w: buku tidak ditemukan", ErrNotFound)
		case errors.Is(err, repository.ErrForeignKeyConflict):
			return fmt.Errorf("%w: tidak dapat menghapus buku yang masih memiliki riwayat peminjaman", ErrConflict)
		default:
			return fmt.Errorf("delete book: %w", err)
		}
	}
	return nil
}

func (s *bookService) verifyRelations(ctx context.Context, authorID, categoryID uint) error {
	if _, err := s.authorRepo.FindByID(ctx, authorID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return fmt.Errorf("%w: penulis_id %d tidak ditemukan", ErrInvalidInput, authorID)
		}
		return fmt.Errorf("verify author: %w", err)
	}

	if _, err := s.categoryRepo.FindByID(ctx, categoryID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return fmt.Errorf("%w: kategori_id %d tidak ditemukan", ErrInvalidInput, categoryID)
		}
		return fmt.Errorf("verify category: %w", err)
	}

	return nil
}
