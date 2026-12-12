package model

import "time"

type Book struct {
	ID            uint      `gorm:"column:id;primaryKey" json:"id"`
	Title         string    `gorm:"column:judul;type:varchar(200);index:idx_buku_judul;not null" json:"judul"`
	ISBN          string    `gorm:"column:isbn;type:varchar(30);uniqueIndex:uq_buku_isbn;not null" json:"isbn"`
	PublishedYear int       `gorm:"column:tahun_terbit;type:int" json:"tahun_terbit"`
	Stock         int       `gorm:"column:stok;type:int;default:0;not null" json:"stok"`
	AuthorID      uint      `gorm:"column:penulis_id;index:idx_buku_penulis_id;not null" json:"penulis_id"`
	CategoryID    uint      `gorm:"column:kategori_id;index:idx_buku_kategori_id;not null" json:"kategori_id"`
	Author        *Author   `gorm:"foreignKey:AuthorID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"penulis,omitempty"`
	Category      *Category `gorm:"foreignKey:CategoryID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"kategori,omitempty"`
	CreatedAt     time.Time `gorm:"column:dibuat_pada;autoCreateTime" json:"dibuat_pada"`
	UpdatedAt     time.Time `gorm:"column:diperbarui_pada;autoUpdateTime" json:"diperbarui_pada"`
}

func (Book) TableName() string {
	return "buku"
}
