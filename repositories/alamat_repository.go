package repositories

import (
	"github.com/Pdilmuhamadd/evermos-backend/config"
	"github.com/Pdilmuhamadd/evermos-backend/models"
)

func CreateAlamat(alamat *models.Alamat) error {
	return config.DB.Create(alamat).Error
}

func GetAlamatByUserID(IdUser uint) ([]models.Alamat, error) {
	var alamat []models.Alamat
	err := config.DB.Where("id_user = ?", IdUser).Find(&alamat).Error
	return alamat, err
}
