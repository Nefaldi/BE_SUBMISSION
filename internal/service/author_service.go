package service

import (
	"context"
	"errors"
	"fmt"

	"library-api/internal/dto"
	"library-api/internal/model"
	"library-api/internal/repository"
)

type AuthorService interface {
	List(ctx context.Context) ([]model.Author, error)
	GetByID(ctx context.Context, id uint) (*model.Author, error)
	Create(ctx context.Context, req dto.AuthorRequest) (*model.Author, error)
	Update(ctx context.Context, id uint, req dto.AuthorRequest) (*model.Author, error)
	Delete(ctx context.Context, id uint) error
}

type authorService struct {
	authorRepo repository.AuthorRepository
}

func NewAuthorService(authorRepo repository.AuthorRepository) AuthorService {
	return &authorService{authorRepo: authorRepo}
}

func (s *authorService) List(ctx context.Context) ([]model.Author, error) {
	authors, err := s.authorRepo.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("list authors: %w", err)
	}
	return authors, nil
}

func (s *authorService) GetByID(ctx context.Context, id uint) (*model.Author, error) {
	author, err := s.authorRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, fmt.Errorf("%w: penulis tidak ditemukan", ErrNotFound)
		}
		return nil, fmt.Errorf("get author: %w", err)
	}
	return author, nil
}

func (s *authorService) Create(ctx context.Context, req dto.AuthorRequest) (*model.Author, error) {
	author := &model.Author{
		Name:        req.Name,
		Bio:         req.Bio,
		Nationality: req.Nationality,
	}

	if err := s.authorRepo.Create(ctx, author); err != nil {
		return nil, fmt.Errorf("create author: %w", err)
	}
	return author, nil
}

func (s *authorService) Update(ctx context.Context, id uint, req dto.AuthorRequest) (*model.Author, error) {
	author, err := s.authorRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, fmt.Errorf("%w: penulis tidak ditemukan", ErrNotFound)
		}
		return nil, fmt.Errorf("find author: %w", err)
	}

	author.Name = req.Name
	author.Bio = req.Bio
	author.Nationality = req.Nationality

	if err := s.authorRepo.Update(ctx, author); err != nil {
		return nil, fmt.Errorf("update author: %w", err)
	}
	return author, nil
}

func (s *authorService) Delete(ctx context.Context, id uint) error {
	if err := s.authorRepo.Delete(ctx, id); err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return fmt.Errorf("%w: penulis tidak ditemukan", ErrNotFound)
		case errors.Is(err, repository.ErrForeignKeyConflict):
			return fmt.Errorf("%w: tidak dapat menghapus penulis yang masih memiliki buku", ErrConflict)
		default:
			return fmt.Errorf("delete author: %w", err)
		}
	}
	return nil
}
