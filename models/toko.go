package models

import "time"

type Toko struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	IdUser    uint      `json:"id_user"`
	NamaToko  string    `json:"nama_toko" gorm:"type:varchar(255)"`
	UrlFoto   string    `json:"url_foto" gorm:"type:varchar(255)"`
	UpdatedAt time.Time `json:"updated_at"`
	CreatedAt time.Time `json:"created_at"`
}
