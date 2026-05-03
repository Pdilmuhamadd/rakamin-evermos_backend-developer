package models

import "time"

type LogProduk struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	IdProduk      uint      `json:"id_produk"`
	NamaProduk    string    `json:"nama_produk" gorm:"type:varchar(255)"`
	Slug          string    `json:"slug" gorm:"type:varchar(255)"`
	HargaReseller string    `json:"harga_reseller" gorm:"type:varchar(255)"`
	HargaKonsumen string    `json:"harga_konsumen" gorm:"type:varchar(255)"`
	Deskripsi     string    `json:"deskripsi" gorm:"type:text"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	IdToko        uint      `json:"id_toko"`
	IdCategory    uint      `json:"id_category"`
}
