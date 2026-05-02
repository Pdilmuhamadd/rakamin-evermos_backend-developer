package services

import (
	"github.com/Pdilmuhamadd/evermos-backend/models"
	"github.com/Pdilmuhamadd/evermos-backend/repositories"
	"golang.org/x/crypto/bcrypt"
)

func RegisterUser(user *models.User) error {
	if err := repositories.CheckUserExists(user.Email, user.NoTelp); err != nil {
		return err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.KataSandi), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.KataSandi = string(hashedPassword)

	namaToko := "Toko " + user.Nama

	return repositories.CreateUserAndToko(user, namaToko)
}
