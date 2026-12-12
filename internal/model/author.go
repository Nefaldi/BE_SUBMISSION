package model

import "time"

type Author struct {
	ID          uint      `gorm:"column:id;primaryKey" json:"id"`
	Name        string    `gorm:"column:nama;type:varchar(120);index:idx_penulis_nama;not null" json:"nama"`
	Bio         string    `gorm:"column:biografi;type:text" json:"biografi"`
	Nationality string    `gorm:"column:kewarganegaraan;type:varchar(80)" json:"kewarganegaraan"`
	Books       []Book    `gorm:"foreignKey:AuthorID" json:"daftar_buku,omitempty"`
	CreatedAt   time.Time `gorm:"column:dibuat_pada;autoCreateTime" json:"dibuat_pada"`
	UpdatedAt   time.Time `gorm:"column:diperbarui_pada;autoUpdateTime" json:"diperbarui_pada"`
}

func (Author) TableName() string {
	return "penulis"
}
