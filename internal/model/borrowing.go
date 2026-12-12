package model

import "time"

const (
	BorrowStatusBorrowed = "dipinjam"
	BorrowStatusReturned = "dikembalikan"
	BorrowStatusOverdue  = "terlambat"
)

type Borrowing struct {
	ID         uint       `gorm:"column:id;primaryKey" json:"id"`
	UserID     uint       `gorm:"column:pengguna_id;index:idx_peminjaman_pengguna_id;not null" json:"pengguna_id"`
	BookID     uint       `gorm:"column:buku_id;index:idx_peminjaman_buku_id;not null" json:"buku_id"`
	BorrowedAt time.Time  `gorm:"column:tanggal_pinjam;not null" json:"tanggal_pinjam"`
	DueDate    time.Time  `gorm:"column:batas_kembali;not null" json:"batas_kembali"`
	ReturnedAt *time.Time `gorm:"column:tanggal_kembali" json:"tanggal_kembali"`
	Status     string     `gorm:"column:status;type:enum('dipinjam','dikembalikan','terlambat');index:idx_peminjaman_status;default:'dipinjam';not null" json:"status"`
	Notes      string     `gorm:"column:catatan;type:text" json:"catatan"`
	User       *User      `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"pengguna,omitempty"`
	Book       *Book      `gorm:"foreignKey:BookID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"buku,omitempty"`
	CreatedAt  time.Time  `gorm:"column:dibuat_pada;autoCreateTime" json:"dibuat_pada"`
	UpdatedAt  time.Time  `gorm:"column:diperbarui_pada;autoUpdateTime" json:"diperbarui_pada"`
}

func (Borrowing) TableName() string {
	return "peminjaman"
}
