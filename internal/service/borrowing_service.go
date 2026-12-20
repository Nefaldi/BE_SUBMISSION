package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"library-api/internal/dto"
	"library-api/internal/model"
	"library-api/internal/repository"
)

const defaultBorrowDurationDays = 14

type BorrowingService interface {
	List(ctx context.Context, userID uint, role string) ([]model.Borrowing, error)
	GetByID(ctx context.Context, id, userID uint, role string) (*model.Borrowing, error)
	Create(ctx context.Context, userID uint, req dto.CreateBorrowingRequest) (*model.Borrowing, error)
	Update(ctx context.Context, id, userID uint, role string, req dto.UpdateBorrowingRequest) (*model.Borrowing, error)
	Delete(ctx context.Context, id, userID uint, role string) error
}

type borrowingService struct {
	borrowingRepo repository.BorrowingRepository
	bookRepo      repository.BookRepository
}

func NewBorrowingService(
	borrowingRepo repository.BorrowingRepository,
	bookRepo repository.BookRepository,
) BorrowingService {
	return &borrowingService{
		borrowingRepo: borrowingRepo,
		bookRepo:      bookRepo,
	}
}

func (s *borrowingService) List(ctx context.Context, userID uint, role string) ([]model.Borrowing, error) {
	if role == model.RoleAdmin {
		borrowings, err := s.borrowingRepo.FindAll(ctx)
		if err != nil {
			return nil, fmt.Errorf("list all borrowings: %w", err)
		}
		return borrowings, nil
	}

	borrowings, err := s.borrowingRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list user borrowings: %w", err)
	}
	return borrowings, nil
}

func (s *borrowingService) GetByID(ctx context.Context, id, userID uint, role string) (*model.Borrowing, error) {
	borrowing, err := s.borrowingRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, fmt.Errorf("%w: data peminjaman tidak ditemukan", ErrNotFound)
		}
		return nil, fmt.Errorf("get borrowing: %w", err)
	}

	if role != model.RoleAdmin && borrowing.UserID != userID {
		return nil, fmt.Errorf("%w: Anda hanya dapat mengakses data peminjaman milik sendiri", ErrForbidden)
	}

	return borrowing, nil
}

func (s *borrowingService) Create(ctx context.Context, userID uint, req dto.CreateBorrowingRequest) (*model.Borrowing, error) {
	now := time.Now().UTC()
	dueDate := req.DueDate
	if dueDate.IsZero() {
		dueDate = now.AddDate(0, 0, defaultBorrowDurationDays)
	}

	borrowing := &model.Borrowing{
		UserID:     userID,
		BookID:     req.BookID,
		BorrowedAt: now,
		DueDate:    dueDate,
		Status:     model.BorrowStatusBorrowed,
		Notes:      req.Notes,
	}

	if err := s.borrowingRepo.Create(ctx, borrowing); err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return nil, fmt.Errorf("%w: buku tidak ditemukan", ErrNotFound)
		case errors.Is(err, repository.ErrOutOfStock):
			return nil, ErrOutOfStock
		default:
			return nil, fmt.Errorf("create borrowing: %w", err)
		}
	}

	return borrowing, nil
}

func (s *borrowingService) Update(ctx context.Context, id, userID uint, role string, req dto.UpdateBorrowingRequest) (*model.Borrowing, error) {
	borrowing, err := s.borrowingRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, fmt.Errorf("%w: data peminjaman tidak ditemukan", ErrNotFound)
		}
		return nil, fmt.Errorf("find borrowing: %w", err)
	}

	if role != model.RoleAdmin && borrowing.UserID != userID {
		return nil, fmt.Errorf("%w: Anda hanya dapat memperbarui data peminjaman milik sendiri", ErrForbidden)
	}

	wasReturned := borrowing.Status == model.BorrowStatusReturned

	if req.Status != "" {
		borrowing.Status = req.Status
	}
	if req.DueDate != nil {
		borrowing.DueDate = *req.DueDate
	}
	if req.ReturnedAt != nil {
		borrowing.ReturnedAt = req.ReturnedAt
	}
	if req.Notes != nil {
		borrowing.Notes = strings.TrimSpace(*req.Notes)
	}

	nowReturned := borrowing.Status == model.BorrowStatusReturned
	stockDelta := 0
	if !wasReturned && nowReturned {
		stockDelta = 1
		if borrowing.ReturnedAt == nil {
			now := time.Now().UTC()
			borrowing.ReturnedAt = &now
		}
	} else if wasReturned && !nowReturned {
		stockDelta = -1
		borrowing.ReturnedAt = nil
	}

	if err := s.borrowingRepo.Update(ctx, borrowing, stockDelta); err != nil {
		if errors.Is(err, repository.ErrOutOfStock) {
			return nil, ErrOutOfStock
		}
		return nil, fmt.Errorf("update borrowing: %w", err)
	}

	return borrowing, nil
}

func (s *borrowingService) Delete(ctx context.Context, id, userID uint, role string) error {
	borrowing, err := s.borrowingRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return fmt.Errorf("%w: data peminjaman tidak ditemukan", ErrNotFound)
		}
		return fmt.Errorf("find borrowing: %w", err)
	}

	if role != model.RoleAdmin && borrowing.UserID != userID {
		return fmt.Errorf("%w: Anda hanya dapat menghapus data peminjaman milik sendiri", ErrForbidden)
	}

	restoreStock := borrowing.Status != model.BorrowStatusReturned
	if err := s.borrowingRepo.Delete(ctx, id, restoreStock, borrowing.BookID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return fmt.Errorf("%w: data peminjaman tidak ditemukan", ErrNotFound)
		}
		return fmt.Errorf("delete borrowing: %w", err)
	}

	return nil
}
