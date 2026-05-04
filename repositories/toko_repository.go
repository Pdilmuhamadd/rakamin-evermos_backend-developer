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

func GetTokoByID(id uint) (*models.Toko, error) {
	var toko models.Toko
	if err := config.DB.First(&toko, id).Error; err != nil {
		return nil, err
	}
	return &toko, nil
}

func GetAllToko(page int, limit int) ([]models.Toko, error) {
	var tokos []models.Toko
	offset := (page - 1) * limit
	err := config.DB.Offset(offset).Limit(limit).Find(&tokos).Error
	return tokos, err
}

func UpdateToko(toko *models.Toko) error {
	return config.DB.Save(toko).Error
}
