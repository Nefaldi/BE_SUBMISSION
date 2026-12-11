package model

import "time"

type Book struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	Title         string    `gorm:"type:varchar(200);index:idx_books_title;not null" json:"title"`
	ISBN          string    `gorm:"column:isbn;type:varchar(30);uniqueIndex:uq_books_isbn;not null" json:"isbn"`
	PublishedYear int       `gorm:"type:int" json:"published_year"`
	Stock         int       `gorm:"type:int;default:0;not null" json:"stock"`
	AuthorID      uint      `gorm:"index:idx_books_author_id;not null" json:"author_id"`
	CategoryID    uint      `gorm:"index:idx_books_category_id;not null" json:"category_id"`
	Author        *Author   `gorm:"foreignKey:AuthorID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"author,omitempty"`
	Category      *Category `gorm:"foreignKey:CategoryID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"category,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
