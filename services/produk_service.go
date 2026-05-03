package services

import (
	"errors"
	"strings"

	"github.com/Pdilmuhamadd/evermos-backend/models"
	"github.com/Pdilmuhamadd/evermos-backend/repositories"
)

func TambahProduk(IdUser uint, produk *models.Produk, fotoUrl string) error {
	toko, err := repositories.GetTokoByUserID(IdUser)
	if err != nil {
		return errors.New("Toko Tidak Ditemukan")
	}

	produk.IdToko = toko.ID

	produk.Slug = strings.ToLower(strings.ReplaceAll(produk.NamaProduk, " ", "="))

	return repositories.CreateProdukDenganFoto(produk, fotoUrl)
}

func GetSemuaProduk(page int, limit int, search string) ([]models.Produk, int64, error) {
	return repositories.GetAllProduk(page, limit, search)
}
