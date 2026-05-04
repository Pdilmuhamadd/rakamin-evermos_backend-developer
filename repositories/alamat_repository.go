package repositories

import (
	"github.com/Pdilmuhamadd/evermos-backend/config"
	"github.com/Pdilmuhamadd/evermos-backend/models"
)

func CreateAlamat(alamat *models.Alamat) error {
	return config.DB.Create(alamat).Error
}

func GetAlamatByUserID(idUser uint) ([]models.Alamat, error) {
	var alamat []models.Alamat
	err := config.DB.Where("id_user = ?", idUser).Find(&alamat).Error
	return alamat, err
}

func GetAlamatByID(id uint, IdUser uint) (*models.Alamat, error) {
	var alamat models.Alamat
	if err := config.DB.Where("id = ? AND id_user = ?", id, IdUser).First(&alamat).Error; err != nil {
		return nil, err
	}
	return &alamat, nil
}

func UpdateAlamat(alamat *models.Alamat) error {
	return config.DB.Save(alamat).Error
}

func DeleteAlamat(id uint, IdUser uint) error {
	return config.DB.Where("id = ? AND id_user = ?", id, IdUser).Delete(&models.Alamat{}).Error
}
