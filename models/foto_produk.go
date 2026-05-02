package models

import "time"

type FotoProduk struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	IdProduk  uint      `json:"id_produk" gorm:"foreignKey:IdProduk"`
	Url       string    `json:"url" gorm:"type:varchar(255)"`
	UpdatedAt time.Time `json:"updated_at"`
	CreatedAt time.Time `json:"created_at"`
}
