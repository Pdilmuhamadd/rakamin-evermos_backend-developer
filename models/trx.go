package models

import "time"

type Trx struct {
	ID               uint      `json:"id" gorm:"primaryKey"`
	IdUser           uint      `json:"id_user"`
	AlamatPengiriman int       `json:"alamat_pengiriman"`
	HargaTotal       int       `json:"harga_total"`
	KodeInvoice      string    `json:"kode_invoice" gorm:"type:varchar(255)"`
	MethodBayar      string    `json:"method_bayar" gorm:"type:varchar(255)"`
	UpdatedAt        time.Time `json:"updated_at"`
	CreatedAt        time.Time `json:"created_at"`
}
