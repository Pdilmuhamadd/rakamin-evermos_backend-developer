package services

import (
	"github.com/Pdilmuhamadd/evermos-backend/models"
	"github.com/Pdilmuhamadd/evermos-backend/repositories"
)

func TambahAlamat(IdUser uint, alamat *models.Alamat) error {
	alamat.IdUser = IdUser
	return repositories.CreateAlamat(alamat)
}

func GetAlamat(IdUser uint) ([]models.Alamat, error) {
	return repositories.GetAlamatByUserID(IdUser)
}
