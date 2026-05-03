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

func LoginUser(email string, password string) (string, error) {
	user, err := repositories.FindUserByEmail(email)
	if err != nil {
		return "", err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.KataSandi), []byte(password))
	if err != nil {
		return "", errors.New("kata sandi salah")
	}

	claims := jwt.MapClaims{
		"id_user":  user.ID,
		"is_admin": user.IsAdmin,
		"exp":      time.Now().Add(time.Hour * 24).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	t, err := token.SignedString([]byte("evermos_secret_ky"))
	if err != nil {
		return "", err
	}

	return t, nil
}
