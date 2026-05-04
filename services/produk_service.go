package services

import (
	"errors"
	"strings"

	"github.com/Pdilmuhamadd/evermos-backend/models"
	"github.com/Pdilmuhamadd/evermos-backend/repositories"
)

func TambahProduk(IdUser uint, produk *models.Produk, fotos []string) error {
	toko, err := repositories.GetTokoByUserID(IdUser)
	if err != nil {
		return errors.New("Toko Tidak Ditemukan")
	}

	produk.IdToko = toko.ID

	produk.Slug = strings.ToLower(strings.ReplaceAll(produk.NamaProduk, " ", "-"))

	return repositories.CreateProduk(produk, fotos)
}

func GetSemuaProduk(page, limit int, nama, IdCat, IdToko, minHarga, maxHarga string) ([]models.Produk, error) {
	return repositories.GetAllProduk(page, limit, nama, IdCat, IdToko, minHarga, maxHarga)
}

func GetProdukByID(id uint) (*models.Produk, error) {
	return repositories.GetProdukByID(id)
}

func UpdateProduk(IdUser uint, IdProduk uint, data *models.Produk) error {
	produkLama, err := repositories.GetProdukByID(IdProduk)
	if err != nil {
		return errors.New("record not found")
	}

	toko, _ := repositories.GetTokoByUserID(IdUser)
	if produkLama.IdToko != toko.ID {
		return errors.New("bukan produk anda")
	}

	produkLama.NamaProduk = data.NamaProduk
	produkLama.HargaReseller = data.HargaReseller
	produkLama.HargaKonsumen = data.HargaKonsumen
	produkLama.Stok = data.Stok
	produkLama.Deskripsi = data.Deskripsi
	produkLama.Slug = strings.ToLower(strings.ReplaceAll(data.NamaProduk, " ", "-"))

	return repositories.UpdateProduk(produkLama)
}

func DeleteProduk(IdUser uint, IdProduk uint) error {
	produk, err := repositories.GetProdukByID(IdProduk)
	if err != nil {
		return errors.New("record not found")
	}

	toko, _ := repositories.GetTokoByUserID(IdUser)
	if produk.IdToko != toko.ID {
		return errors.New("bukan produk anda")
	}

	return repositories.DeleteProduk(IdProduk)
}
