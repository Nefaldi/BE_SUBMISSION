package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"library-api/internal/model"
	"library-api/internal/repository"
)

type externalBookInput struct {
	Title         string
	ISBN          string
	PublishedYear int
	Stock         int
	AuthorName    string
	CategoryName  string
	CategoryDesc  string
}

func normalizePagination(limit, page int) (int, int) {
	if limit <= 0 {
		limit = 10
	} else if limit > 50 {
		limit = 50
	}
	if page <= 0 {
		page = 1
	}
	return limit, page
}

func importExternalBook(
	ctx context.Context,
	bookRepo repository.BookRepository,
	authorRepo repository.AuthorRepository,
	categoryRepo repository.CategoryRepository,
	in externalBookInput,
) (*model.Book, error) {
	existing, err := bookRepo.FindByISBN(ctx, in.ISBN)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, fmt.Errorf("check existing book: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("%w: book with identifier %s already exists", ErrConflict, in.ISBN)
	}

	authorName := truncate(strings.TrimSpace(in.AuthorName), 120)
	if authorName == "" {
		authorName = "Penulis Tidak Diketahui"
	}
	author, err := findOrCreateAuthor(ctx, authorRepo, authorName)
	if err != nil {
		return nil, err
	}

	categoryName := truncate(strings.TrimSpace(in.CategoryName), 100)
	if categoryName == "" {
		categoryName = "Umum"
	}
	category, err := findOrCreateCategory(ctx, categoryRepo, categoryName, in.CategoryDesc)
	if err != nil {
		return nil, err
	}

	stock := in.Stock
	if stock <= 0 {
		stock = 1
	}

	book := &model.Book{
		Title:         truncate(strings.TrimSpace(in.Title), 200),
		ISBN:          truncate(strings.TrimSpace(in.ISBN), 30),
		PublishedYear: in.PublishedYear,
		Stock:         stock,
		AuthorID:      author.ID,
		CategoryID:    category.ID,
	}

	if err := bookRepo.Create(ctx, book); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return nil, fmt.Errorf("%w: book with identifier %s already exists", ErrConflict, in.ISBN)
		}
		return nil, fmt.Errorf("save imported book: %w", err)
	}

	return book, nil
}

func findOrCreateAuthor(ctx context.Context, authorRepo repository.AuthorRepository, name string) (*model.Author, error) {
	author, err := authorRepo.FindByName(ctx, name)
	if err == nil {
		return author, nil
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return nil, fmt.Errorf("find author: %w", err)
	}

	author = &model.Author{Name: name}
	if err := authorRepo.Create(ctx, author); err != nil {
		return nil, fmt.Errorf("create imported author: %w", err)
	}
	return author, nil
}

func findOrCreateCategory(ctx context.Context, categoryRepo repository.CategoryRepository, name, description string) (*model.Category, error) {
	category, err := categoryRepo.FindByName(ctx, name)
	if err == nil {
		return category, nil
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return nil, fmt.Errorf("find category: %w", err)
	}

	category = &model.Category{
		Name:        name,
		Description: description,
	}
	if err := categoryRepo.Create(ctx, category); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return categoryRepo.FindByName(ctx, name)
		}
		return nil, fmt.Errorf("create imported category: %w", err)
	}
	return category, nil
}

func truncate(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen])
}
