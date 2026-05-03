package repositories

import (
	"github.com/Pdilmuhamadd/evermos-backend/config"
	"github.com/Pdilmuhamadd/evermos-backend/models"
)

func GetTokoByUserID(IdUser uint) (*models.Toko, error) {
	var toko models.Toko
	if err := config.DB.Where("id_user = ?", IdUser).First(&toko).Error; err != nil {
		return nil, err
	}
	return &toko, nil
}

func UpdateToko(toko *models.Toko) error {
	return config.DB.Save(toko).Error
}
