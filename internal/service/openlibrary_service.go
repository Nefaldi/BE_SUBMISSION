package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"library-api/internal/model"
	"library-api/internal/repository"
	"library-api/pkg/openlibrary"
)

var yearPattern = regexp.MustCompile(`\b(1\d{3}|20\d{2})\b`)

type OpenLibraryService interface {
	SearchBooks(ctx context.Context, query string, limit, page int) (*openlibrary.SearchResult, error)
	GetBookByISBN(ctx context.Context, isbn string) (*openlibrary.BookDetail, error)
	ImportBookByISBN(ctx context.Context, isbn string, stock int) (*model.Book, error)
}

type openLibraryService struct {
	client       openlibrary.Client
	bookRepo     repository.BookRepository
	authorRepo   repository.AuthorRepository
	categoryRepo repository.CategoryRepository
}

func NewOpenLibraryService(
	client openlibrary.Client,
	bookRepo repository.BookRepository,
	authorRepo repository.AuthorRepository,
	categoryRepo repository.CategoryRepository,
) OpenLibraryService {
	return &openLibraryService{
		client:       client,
		bookRepo:     bookRepo,
		authorRepo:   authorRepo,
		categoryRepo: categoryRepo,
	}
}

func (s *openLibraryService) SearchBooks(ctx context.Context, query string, limit, page int) (*openlibrary.SearchResult, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, fmt.Errorf("%w: query parameter 'q' is required", ErrInvalidInput)
	}

	if limit <= 0 {
		limit = 10
	} else if limit > 50 {
		limit = 50
	}
	if page <= 0 {
		page = 1
	}

	res, err := s.client.SearchBooks(ctx, query, limit, page)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrExternalAPI, err)
	}

	return res, nil
}

func (s *openLibraryService) GetBookByISBN(ctx context.Context, isbn string) (*openlibrary.BookDetail, error) {
	isbn = strings.TrimSpace(isbn)
	if isbn == "" {
		return nil, fmt.Errorf("%w: isbn is required", ErrInvalidInput)
	}

	detail, err := s.client.GetBookByISBN(ctx, isbn)
	if err != nil {
		if errors.Is(err, openlibrary.ErrBookNotFound) {
			return nil, fmt.Errorf("%w: book not found in Open Library", ErrNotFound)
		}
		return nil, fmt.Errorf("%w: %v", ErrExternalAPI, err)
	}

	return detail, nil
}

func (s *openLibraryService) ImportBookByISBN(ctx context.Context, isbn string, stock int) (*model.Book, error) {
	detail, err := s.GetBookByISBN(ctx, isbn)
	if err != nil {
		return nil, err
	}

	existing, err := s.bookRepo.FindByISBN(ctx, detail.ISBN)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, fmt.Errorf("check existing book: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("%w: book with ISBN %s already exists", ErrConflict, detail.ISBN)
	}

	authorName := "Penulis Tidak Diketahui"
	if len(detail.Authors) > 0 && strings.TrimSpace(detail.Authors[0]) != "" {
		authorName = truncate(strings.TrimSpace(detail.Authors[0]), 120)
	}
	author, err := s.findOrCreateAuthor(ctx, authorName)
	if err != nil {
		return nil, err
	}

	categoryName := "Umum"
	if len(detail.Subjects) > 0 && strings.TrimSpace(detail.Subjects[0]) != "" {
		categoryName = truncate(strings.TrimSpace(detail.Subjects[0]), 100)
	}
	category, err := s.findOrCreateCategory(ctx, categoryName)
	if err != nil {
		return nil, err
	}

	if stock <= 0 {
		stock = 1
	}

	book := &model.Book{
		Title:         truncate(strings.TrimSpace(detail.Title), 200),
		ISBN:          truncate(detail.ISBN, 30),
		PublishedYear: parseYear(detail.PublishDate),
		Stock:         stock,
		AuthorID:      author.ID,
		CategoryID:    category.ID,
	}

	if err := s.bookRepo.Create(ctx, book); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return nil, fmt.Errorf("%w: book with ISBN %s already exists", ErrConflict, detail.ISBN)
		}
		return nil, fmt.Errorf("save imported book: %w", err)
	}

	return book, nil
}

func (s *openLibraryService) findOrCreateAuthor(ctx context.Context, name string) (*model.Author, error) {
	author, err := s.authorRepo.FindByName(ctx, name)
	if err == nil {
		return author, nil
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return nil, fmt.Errorf("find author: %w", err)
	}

	author = &model.Author{Name: name}
	if err := s.authorRepo.Create(ctx, author); err != nil {
		return nil, fmt.Errorf("create imported author: %w", err)
	}
	return author, nil
}

func (s *openLibraryService) findOrCreateCategory(ctx context.Context, name string) (*model.Category, error) {
	category, err := s.categoryRepo.FindByName(ctx, name)
	if err == nil {
		return category, nil
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return nil, fmt.Errorf("find category: %w", err)
	}

	category = &model.Category{
		Name:        name,
		Description: "Diimpor dari Open Library",
	}
	if err := s.categoryRepo.Create(ctx, category); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return s.categoryRepo.FindByName(ctx, name)
		}
		return nil, fmt.Errorf("create imported category: %w", err)
	}
	return category, nil
}

func parseYear(raw string) int {
	match := yearPattern.FindString(raw)
	if match == "" {
		return 0
	}
	year, err := strconv.Atoi(match)
	if err != nil {
		return 0
	}
	return year
}

func truncate(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen])
}
