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
		return nil, fmt.Errorf("%w: parameter query 'q' wajib diisi", ErrInvalidInput)
	}

	limit, page = normalizePagination(limit, page)

	res, err := s.client.SearchWorks(ctx, query, strings.TrimSpace(workType), limit, page)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrExternalAPI, err)
	}

	return res, nil
}

func (s *crossrefService) GetWorkByDOI(ctx context.Context, doi string) (*crossref.WorkDetail, error) {
	doi = strings.TrimSpace(doi)
	if doi == "" {
		return nil, fmt.Errorf("%w: doi wajib diisi", ErrInvalidInput)
	}

	detail, err := s.client.GetWorkByDOI(ctx, doi)
	if err != nil {
		if errors.Is(err, crossref.ErrWorkNotFound) {
			return nil, fmt.Errorf("%w: karya tidak ditemukan di Crossref", ErrNotFound)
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

	authorName := detail.Publisher
	if len(detail.Authors) > 0 && strings.TrimSpace(detail.Authors[0]) != "" {
		authorName = detail.Authors[0]
	}

	categoryName := detail.Type
	if len(detail.Subjects) > 0 && strings.TrimSpace(detail.Subjects[0]) != "" {
		categoryName = detail.Subjects[0]
	}

	title := strings.TrimSpace(detail.Title)
	if title == "" {
		title = detail.DOI
	}

	return importExternalBook(ctx, s.bookRepo, s.authorRepo, s.categoryRepo, externalBookInput{
		Title:         title,
		ISBN:          resolveCrossrefISBN(detail),
		PublishedYear: detail.PublishedYear,
		Stock:         stock,
		AuthorName:    authorName,
		CategoryName:  categoryName,
		CategoryDesc:  "Diimpor dari Crossref",
	})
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
