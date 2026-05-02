package models

import "time"

type Alamat struct {
	ID             uint      `json:"id" gorm:"primaryKey"`
	IdUser         uint      `json:"id_user"`
	JudulAlamat    string    `json:"judul_alamat" gorm:"type:varchar(255)"`
	NamaPenerima   string    `json:"nama_penerima" gorm:"type:varchar(255)"`
	NoTelpPenerima string    `json:"no_telp_penerima" gorm:"type:varchar(255)"`
	DetailAlamat   string    `json:"detail_alamat" gorm:"type:varchar(255)"`
	UpdatedAt      time.Time `json:"updated_at"`
	CreatedAt      time.Time `json:"created_at"`
}
