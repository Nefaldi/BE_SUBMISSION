package model

import "time"

type Category struct {
	ID          uint      `gorm:"column:id;primaryKey" json:"id"`
	Name        string    `gorm:"column:nama;type:varchar(100);uniqueIndex:uq_kategori_nama;not null" json:"nama"`
	Description string    `gorm:"column:deskripsi;type:text" json:"deskripsi"`
	Books       []Book    `gorm:"foreignKey:CategoryID" json:"daftar_buku,omitempty"`
	CreatedAt   time.Time `gorm:"column:dibuat_pada;autoCreateTime" json:"dibuat_pada"`
	UpdatedAt   time.Time `gorm:"column:diperbarui_pada;autoUpdateTime" json:"diperbarui_pada"`
}

func (Category) TableName() string {
	return "kategori"
}
