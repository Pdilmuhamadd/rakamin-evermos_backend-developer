package services

import (
	"github.com/Pdilmuhamadd/evermos-backend/models"
	"github.com/Pdilmuhamadd/evermos-backend/repositories"
)

func GetMyToko(IdUser uint) (*models.Toko, error) {
	return repositories.GetTokoByUserID(IdUser)
}

func GetTokoByID(id uint) (*models.Toko, error) {
	return repositories.GetTokoByID(id)
}

func GetAllToko(page int, limit int) ([]models.Toko, error) {
	return repositories.GetAllToko(page, limit)
}

func UpdateMyToko(IdUser uint, dataUpdate *models.Toko) (*models.Toko, error) {
	toko, err := repositories.GetTokoByUserID(IdUser)
	if err != nil {
		return nil, err
	}

	toko.NamaToko = dataUpdate.NamaToko
	toko.UrlFoto = dataUpdate.UrlFoto

	if err := repositories.UpdateToko(toko); err != nil {
		return nil, err
	}
	return toko, nil
}
