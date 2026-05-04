package models

import "time"

type Produk struct {
	ID            uint         `json:"id" gorm:"primaryKey"`
	NamaProduk    string       `json:"nama_produk" gorm:"type:varchar(255)"`
	Slug          string       `json:"slug" gorm:"type:varchar(255)"`
	HargaReseller string       `json:"harga_reseler" gorm:"column:harga_reseller;type:varchar(255)"`
	HargaKonsumen string       `json:"harga_konsumen" gorm:"type:varchar(255)"`
	Stok          int          `json:"stok"`
	Deskripsi     string       `json:"deskripsi" gorm:"type:text"`
	IdToko        uint         `json:"-" gorm:"column:id_toko"`
	IdCategory    uint         `json:"-" gorm:"column:id_category"`
	Toko          Toko         `json:"toko" gorm:"foreignKey:IdToko"`
	Category      Category     `json:"category" gorm:"foreignKey:IdCategory"`
	Photos        []FotoProduk `json:"photos" gorm:"foreignKey:IdProduk"`
	CreatedAt     time.Time    `json:"-"`
	UpdatedAt     time.Time    `json:"-"`
}
