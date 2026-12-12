package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"library-api/internal/model"
	"library-api/internal/repository"
	"library-api/pkg/crossref"
)

type CrossrefService interface {
	SearchWorks(ctx context.Context, query, workType string, limit, page int) (*crossref.SearchResult, error)
	GetWorkByDOI(ctx context.Context, doi string) (*crossref.WorkDetail, error)
	ImportWorkByDOI(ctx context.Context, doi string, stock int) (*model.Book, error)
}

type crossrefService struct {
	client       crossref.Client
	bookRepo     repository.BookRepository
	authorRepo   repository.AuthorRepository
	categoryRepo repository.CategoryRepository
}

func NewCrossrefService(
	client crossref.Client,
	bookRepo repository.BookRepository,
	authorRepo repository.AuthorRepository,
	categoryRepo repository.CategoryRepository,
) CrossrefService {
	return &crossrefService{
		client:       client,
		bookRepo:     bookRepo,
		authorRepo:   authorRepo,
		categoryRepo: categoryRepo,
	}
}

func (s *crossrefService) SearchWorks(ctx context.Context, query, workType string, limit, page int) (*crossref.SearchResult, error) {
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

	res, err := s.client.SearchWorks(ctx, query, strings.TrimSpace(workType), limit, page)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrExternalAPI, err)
	}

	return res, nil
}

func (s *crossrefService) GetWorkByDOI(ctx context.Context, doi string) (*crossref.WorkDetail, error) {
	doi = strings.TrimSpace(doi)
	if doi == "" {
		return nil, fmt.Errorf("%w: doi is required", ErrInvalidInput)
	}

	detail, err := s.client.GetWorkByDOI(ctx, doi)
	if err != nil {
		if errors.Is(err, crossref.ErrWorkNotFound) {
			return nil, fmt.Errorf("%w: work not found in Crossref", ErrNotFound)
		}
		return nil, fmt.Errorf("%w: %v", ErrExternalAPI, err)
	}

	return detail, nil
}

func (s *crossrefService) ImportWorkByDOI(ctx context.Context, doi string, stock int) (*model.Book, error) {
	detail, err := s.GetWorkByDOI(ctx, doi)
	if err != nil {
		return nil, err
	}

	isbn := resolveCrossrefISBN(detail)
	existing, err := s.bookRepo.FindByISBN(ctx, isbn)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, fmt.Errorf("check existing book: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("%w: book with identifier %s already exists", ErrConflict, isbn)
	}

	authorName := "Penulis Tidak Diketahui"
	if len(detail.Authors) > 0 && strings.TrimSpace(detail.Authors[0]) != "" {
		authorName = truncate(strings.TrimSpace(detail.Authors[0]), 120)
	} else if strings.TrimSpace(detail.Publisher) != "" {
		authorName = truncate(strings.TrimSpace(detail.Publisher), 120)
	}
	author, err := s.findOrCreateAuthor(ctx, authorName)
	if err != nil {
		return nil, err
	}

	categoryName := "Umum"
	if len(detail.Subjects) > 0 && strings.TrimSpace(detail.Subjects[0]) != "" {
		categoryName = truncate(strings.TrimSpace(detail.Subjects[0]), 100)
	} else if strings.TrimSpace(detail.Type) != "" {
		categoryName = truncate(strings.TrimSpace(detail.Type), 100)
	}
	category, err := s.findOrCreateCategory(ctx, categoryName)
	if err != nil {
		return nil, err
	}

	if stock <= 0 {
		stock = 1
	}

	title := strings.TrimSpace(detail.Title)
	if title == "" {
		title = detail.DOI
	}

	book := &model.Book{
		Title:         truncate(title, 200),
		ISBN:          isbn,
		PublishedYear: detail.PublishedYear,
		Stock:         stock,
		AuthorID:      author.ID,
		CategoryID:    category.ID,
	}

	if err := s.bookRepo.Create(ctx, book); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return nil, fmt.Errorf("%w: book with identifier %s already exists", ErrConflict, isbn)
		}
		return nil, fmt.Errorf("save imported book: %w", err)
	}

	return book, nil
}

func (s *crossrefService) findOrCreateAuthor(ctx context.Context, name string) (*model.Author, error) {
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

func (s *crossrefService) findOrCreateCategory(ctx context.Context, name string) (*model.Category, error) {
	category, err := s.categoryRepo.FindByName(ctx, name)
	if err == nil {
		return category, nil
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return nil, fmt.Errorf("find category: %w", err)
	}

	category = &model.Category{
		Name:        name,
		Description: "Diimpor dari Crossref",
	}
	if err := s.categoryRepo.Create(ctx, category); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return s.categoryRepo.FindByName(ctx, name)
		}
		return nil, fmt.Errorf("create imported category: %w", err)
	}
	return category, nil
}

func resolveCrossrefISBN(detail *crossref.WorkDetail) string {
	replacer := strings.NewReplacer("-", "", " ", "")
	for _, raw := range detail.ISBNs {
		cleaned := replacer.Replace(strings.TrimSpace(raw))
		if cleaned != "" {
			return truncate(cleaned, 30)
		}
	}
	return truncate("DOI:"+strings.TrimSpace(detail.DOI), 30)
}
