package model

import "time"

type Category struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"type:varchar(100);uniqueIndex:uq_categories_name;not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	Books       []Book    `gorm:"foreignKey:CategoryID" json:"books,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
