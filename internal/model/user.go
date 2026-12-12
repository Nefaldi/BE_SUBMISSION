package model

import "time"

const (
	RoleAdmin  = "admin"
	RoleMember = "anggota"
)

type User struct {
	ID           uint      `gorm:"column:id;primaryKey" json:"id"`
	Name         string    `gorm:"column:nama;type:varchar(100);not null" json:"nama"`
	Email        string    `gorm:"column:email;type:varchar(150);uniqueIndex:uq_pengguna_email;not null" json:"email"`
	PasswordHash string    `gorm:"column:kata_sandi_hash;type:varchar(255);not null" json:"-"`
	Role         string    `gorm:"column:peran;type:enum('admin','anggota');default:'anggota';not null" json:"peran"`
	CreatedAt    time.Time `gorm:"column:dibuat_pada;autoCreateTime" json:"dibuat_pada"`
	UpdatedAt    time.Time `gorm:"column:diperbarui_pada;autoUpdateTime" json:"diperbarui_pada"`
}

func (User) TableName() string {
	return "pengguna"
}
