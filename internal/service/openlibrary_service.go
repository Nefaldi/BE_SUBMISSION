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
		return nil, fmt.Errorf("%w: parameter query 'q' wajib diisi", ErrInvalidInput)
	}

	limit, page = normalizePagination(limit, page)

	res, err := s.client.SearchBooks(ctx, query, limit, page)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrExternalAPI, err)
	}

	return res, nil
}

func (s *openLibraryService) GetBookByISBN(ctx context.Context, isbn string) (*openlibrary.BookDetail, error) {
	isbn = strings.TrimSpace(isbn)
	if isbn == "" {
		return nil, fmt.Errorf("%w: isbn wajib diisi", ErrInvalidInput)
	}

	detail, err := s.client.GetBookByISBN(ctx, isbn)
	if err != nil {
		if errors.Is(err, openlibrary.ErrBookNotFound) {
			return nil, fmt.Errorf("%w: buku tidak ditemukan di Open Library", ErrNotFound)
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

	authorName := ""
	if len(detail.Authors) > 0 {
		authorName = detail.Authors[0]
	}

	categoryName := ""
	if len(detail.Subjects) > 0 {
		categoryName = detail.Subjects[0]
	}

	return importExternalBook(ctx, s.bookRepo, s.authorRepo, s.categoryRepo, externalBookInput{
		Title:         detail.Title,
		ISBN:          detail.ISBN,
		PublishedYear: parseYear(detail.PublishDate),
		Stock:         stock,
		AuthorName:    authorName,
		CategoryName:  categoryName,
		CategoryDesc:  "Diimpor dari Open Library",
	})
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
