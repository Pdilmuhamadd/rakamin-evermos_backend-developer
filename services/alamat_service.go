package services

import (
	"github.com/Pdilmuhamadd/evermos-backend/models"
	"github.com/Pdilmuhamadd/evermos-backend/repositories"
)

func TambahAlamat(IdUser uint, alamat *models.Alamat) error {
	alamat.IdUser = IdUser
	return repositories.CreateAlamat(alamat)
}

func GetAlamatKu(idUser uint) ([]models.Alamat, error) {
	return repositories.GetAlamatByUserID(idUser)
}

func GetAlamatByID(id uint, IdUser uint) (*models.Alamat, error) {
	return repositories.GetAlamatByID(id, IdUser)
}

func UpdateAlamat(id uint, IdUser uint, data *models.Alamat) error {
	alamat, err := repositories.GetAlamatByID(id, IdUser)
	if err != nil {
		return err
	}

	alamat.JudulAlamat = data.JudulAlamat
	alamat.NamaPenerima = data.NamaPenerima
	alamat.NoTelpPenerima = data.NoTelpPenerima
	alamat.DetailAlamat = data.DetailAlamat
	return repositories.UpdateAlamat(alamat)
}

func DeleteAlamat(id uint, IdUser uint) error {
	return repositories.DeleteAlamat(id, IdUser)
}
