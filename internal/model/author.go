package model

import "time"

type Author struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"type:varchar(120);index:idx_authors_name;not null" json:"name"`
	Bio         string    `gorm:"type:text" json:"bio"`
	Nationality string    `gorm:"type:varchar(80)" json:"nationality"`
	Books       []Book    `gorm:"foreignKey:AuthorID" json:"books,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
