package models

import "time"

type Produk struct {
	ID            uint         `json:"id" gorm:"primaryKey"`
	NamaProduk    string       `json:"nama_produk" gorm:"type:varchar(255)"`
	Slug          string       `json:"slug" gorm:"type:varchar(255)"`
	HargaReseller string       `json:"harga_reseller" gorm:"type:varchar(255)"`
	HargaKonsumen string       `json:"harga_konsumen" gorm:"type:varchar(255)"`
	Stok          int          `json:"stok"`
	Deskripsi     string       `json:"deskripsi" gorm:"type:text"`
	FotoProduk    []FotoProduk `json:"photos" gorm:"foreignKey:IdProduk"`
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`
	IdToko        uint         `json:"id_toko" gorm:"foreignKey:IdToko"`
	IdCategory    uint         `json:"id_category" gorm:"foreignKey:IdCategory"`
}
