package services

import (
	"errors"
	"time"

	"github.com/Pdilmuhamadd/evermos-backend/models"
	"github.com/Pdilmuhamadd/evermos-backend/repositories"
	"github.com/golang-jwt/jwt/v5"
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

func LoginUser(noTelp string, password string) (*models.User, string, error) {
	user, err := repositories.FindUserByNoTelp(noTelp)
	if err != nil {
		return nil, "", err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.KataSandi), []byte(password))
	if err != nil {
		return nil, "", errors.New("No Telp atau kata sandi salah")
	}

	claims := jwt.MapClaims{
		"id_user":  user.ID,
		"is_admin": user.IsAdmin,
		"exp":      time.Now().Add(time.Hour * 24).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	t, err := token.SignedString([]byte("evermos-secret-key"))
	if err != nil {
		return nil, "", err
	}

	return user, t, nil
}
