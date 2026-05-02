package models

import "time"

type DetailTrx struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	IdTrx       uint      `json:"id_trx"`
	IdLogProduk uint      `json:"id_log_produk"`
	IdToko      uint      `json:"id_toko"`
	Kuantitas   int       `json:"kuantitas"`
	HargaTotal  int       `json:"harga_total"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
