package repositories

import (
	"errors"

	"github.com/Pdilmuhamadd/evermos-backend/config"
	"github.com/Pdilmuhamadd/evermos-backend/models"
)

func CheckUserExists(email string, no_telp string) error {
	var user models.User
	config.DB.Where("email = ? OR no_telp = ? ", email, no_telp).First(&user)

	if user.ID != 0 {
		return errors.New("Email atau No Telepon Sudah Terdaftar")
	}
	return nil
}

func CreateUserAndToko(user *models.User, namaToko string) error {
	tx := config.DB.Begin()

	if err := tx.Create(user).Error; err != nil {
		tx.Rollback()
		return err
	}

	toko := models.Toko{
		IdUser:   user.ID,
		NamaToko: namaToko,
	}

	if err := tx.Create(&toko).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func FindUserByNoTelp(noTelp string) (*models.User, error) {
	var user models.User
	if err := config.DB.Where("no_telp = ?", noTelp).First(&user).Error; err != nil {
		return nil, errors.New("No Telp atau kata sandi salah")
	}
	return &user, nil
}
