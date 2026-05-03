package services

import (
	"github.com/Pdilmuhamadd/evermos-backend/models"
	"github.com/Pdilmuhamadd/evermos-backend/repositories"
)

func GetProfile(IdUser uint) (*models.User, error) {
	return repositories.GetUserByID(IdUser)
}

func UpdateProfile(IdUser uint, dataUpdate *models.User) (*models.User, error) {
	user, err := repositories.GetUserByID(IdUser)
	if err != nil {
		return nil, err
	}

	user.Nama = dataUpdate.Nama
	user.NoTelp = dataUpdate.NoTelp
	user.TanggalLahir = dataUpdate.TanggalLahir
	user.JenisKelamin = dataUpdate.JenisKelamin
	user.Tentang = dataUpdate.Tentang
	user.Pekerjaan = dataUpdate.Pekerjaan
	user.IdProvinsi = dataUpdate.IdProvinsi
	user.IdKota = dataUpdate.IdKota

	if err := repositories.UpdateUser(user); err != nil {
		return nil, err
	}

	return user, nil
}
