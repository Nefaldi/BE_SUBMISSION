package repository

import (
	"context"

	"library-api/internal/model"

	"gorm.io/gorm"
)

type BorrowingRepository interface {
	FindAll(ctx context.Context) ([]model.Borrowing, error)
	FindByUserID(ctx context.Context, userID uint) ([]model.Borrowing, error)
	FindByID(ctx context.Context, id uint) (*model.Borrowing, error)
	Create(ctx context.Context, borrowing *model.Borrowing) error
	Update(ctx context.Context, borrowing *model.Borrowing, stockDelta int) error
	Delete(ctx context.Context, id uint, restoreStock bool, bookID uint) error
}

type borrowingRepository struct {
	db *gorm.DB
}

func NewBorrowingRepository(db *gorm.DB) BorrowingRepository {
	return &borrowingRepository{db: db}
}

func (r *borrowingRepository) preload(q *gorm.DB) *gorm.DB {
	return q.Preload("User").Preload("Book").Preload("Book.Author").Preload("Book.Category")
}

func (r *borrowingRepository) FindAll(ctx context.Context) ([]model.Borrowing, error) {
	var borrowings []model.Borrowing
	err := r.preload(r.db.WithContext(ctx)).Order("id DESC").Find(&borrowings).Error
	if err != nil {
		return nil, translateError(err)
	}
	return borrowings, nil
}

func (r *borrowingRepository) FindByUserID(ctx context.Context, userID uint) ([]model.Borrowing, error) {
	var borrowings []model.Borrowing
	err := r.preload(r.db.WithContext(ctx)).
		Where("user_id = ?", userID).
		Order("id DESC").
		Find(&borrowings).Error
	if err != nil {
		return nil, translateError(err)
	}
	return borrowings, nil
}

func (r *borrowingRepository) FindByID(ctx context.Context, id uint) (*model.Borrowing, error) {
	var borrowing model.Borrowing
	if err := r.preload(r.db.WithContext(ctx)).First(&borrowing, id).Error; err != nil {
		return nil, translateError(err)
	}
	return &borrowing, nil
}

func (r *borrowingRepository) Create(ctx context.Context, borrowing *model.Borrowing) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var book model.Book
		if err := tx.First(&book, borrowing.BookID).Error; err != nil {
			return translateError(err)
		}

		res := tx.Model(&model.Book{}).
			Where("id = ? AND stock > 0", borrowing.BookID).
			Update("stock", gorm.Expr("stock - 1"))
		if res.Error != nil {
			return translateError(res.Error)
		}
		if res.RowsAffected == 0 {
			return ErrOutOfStock
		}

		if err := tx.Create(borrowing).Error; err != nil {
			return translateError(err)
		}

		return translateError(r.preload(tx).First(borrowing, borrowing.ID).Error)
	})
}

func (r *borrowingRepository) Update(ctx context.Context, borrowing *model.Borrowing, stockDelta int) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if stockDelta > 0 {
			if err := tx.Model(&model.Book{}).
				Where("id = ?", borrowing.BookID).
				Update("stock", gorm.Expr("stock + ?", stockDelta)).Error; err != nil {
				return translateError(err)
			}
		} else if stockDelta < 0 {
			need := -stockDelta
			res := tx.Model(&model.Book{}).
				Where("id = ? AND stock >= ?", borrowing.BookID, need).
				Update("stock", gorm.Expr("stock - ?", need))
			if res.Error != nil {
				return translateError(res.Error)
			}
			if res.RowsAffected == 0 {
				return ErrOutOfStock
			}
		}

		if err := tx.Omit("User", "Book").Save(borrowing).Error; err != nil {
			return translateError(err)
		}

		return translateError(r.preload(tx).First(borrowing, borrowing.ID).Error)
	})
}

func (r *borrowingRepository) Delete(ctx context.Context, id uint, restoreStock bool, bookID uint) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Delete(&model.Borrowing{}, id)
		if res.Error != nil {
			return translateError(res.Error)
		}
		if res.RowsAffected == 0 {
			return ErrNotFound
		}

		if restoreStock {
			if err := tx.Model(&model.Book{}).
				Where("id = ?", bookID).
				Update("stock", gorm.Expr("stock + 1")).Error; err != nil {
				return translateError(err)
			}
		}

		return nil
	})
}
