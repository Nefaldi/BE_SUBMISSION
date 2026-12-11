package repository

import (
	"context"

	"library-api/internal/model"

	"gorm.io/gorm"
)

type AuthorRepository interface {
	FindAll(ctx context.Context) ([]model.Author, error)
	FindByID(ctx context.Context, id uint) (*model.Author, error)
	FindByName(ctx context.Context, name string) (*model.Author, error)
	Create(ctx context.Context, author *model.Author) error
	Update(ctx context.Context, author *model.Author) error
	Delete(ctx context.Context, id uint) error
}

type authorRepository struct {
	db *gorm.DB
}

func NewAuthorRepository(db *gorm.DB) AuthorRepository {
	return &authorRepository{db: db}
}

func (r *authorRepository) FindAll(ctx context.Context) ([]model.Author, error) {
	var authors []model.Author
	if err := r.db.WithContext(ctx).Order("id DESC").Find(&authors).Error; err != nil {
		return nil, translateError(err)
	}
	return authors, nil
}

func (r *authorRepository) FindByID(ctx context.Context, id uint) (*model.Author, error) {
	var author model.Author
	if err := r.db.WithContext(ctx).Preload("Books").First(&author, id).Error; err != nil {
		return nil, translateError(err)
	}
	return &author, nil
}

func (r *authorRepository) FindByName(ctx context.Context, name string) (*model.Author, error) {
	var author model.Author
	if err := r.db.WithContext(ctx).Where("LOWER(name) = LOWER(?)", name).First(&author).Error; err != nil {
		return nil, translateError(err)
	}
	return &author, nil
}

func (r *authorRepository) Create(ctx context.Context, author *model.Author) error {
	return translateError(r.db.WithContext(ctx).Create(author).Error)
}

func (r *authorRepository) Update(ctx context.Context, author *model.Author) error {
	return translateError(r.db.WithContext(ctx).Save(author).Error)
}

func (r *authorRepository) Delete(ctx context.Context, id uint) error {
	res := r.db.WithContext(ctx).Delete(&model.Author{}, id)
	if res.Error != nil {
		return translateError(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
