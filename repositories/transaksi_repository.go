package repositories

import (
	"strconv"

	"github.com/Pdilmuhamadd/evermos-backend/config"
	"github.com/Pdilmuhamadd/evermos-backend/models"
)

type KeranjangInput struct {
	IdProduk  uint `json:"id_produk"`
	Kuantitas int  `json:"kuantitas"`
}

func CreateTransaksi(trx *models.Trx, keranjang []KeranjangInput) error {
	tx := config.DB.Begin()

	if err := tx.Create(trx).Error; err != nil {
		tx.Rollback()
		return err
	}

	for _, item := range keranjang {
		var produk models.Produk
		if err := tx.First(&produk, item.IdProduk).Error; err != nil {
			tx.Rollback()
			return err
		}

		logProduk := models.LogProduk{
			IdProduk:      produk.ID,
			NamaProduk:    produk.NamaProduk,
			Slug:          produk.Slug,
			HargaReseller: produk.HargaReseller,
			HargaKonsumen: produk.HargaKonsumen,
			Deskripsi:     produk.Deskripsi,
			IdToko:        produk.IdToko,
			IdCategory:    produk.IdCategory,
		}
		if err := tx.Create(&logProduk).Error; err != nil {
			tx.Rollback()
			return err
		}

		harga, _ := strconv.Atoi(produk.HargaKonsumen)
		subTotal := harga * item.Kuantitas

		detail := models.DetailTrx{
			IdTrx:       trx.ID,
			IdLogProduk: logProduk.ID,
			IdToko:      produk.IdToko,
			Kuantitas:   item.Kuantitas,
			HargaTotal:  subTotal,
		}
		if err := tx.Create(&detail).Error; err != nil {
			tx.Rollback()
			return err
		}

		trx.HargaTotal += subTotal
	}

	if err := tx.Save(trx).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func GetTransaksiUser(IdUser uint) ([]models.Trx, error) {
	var trxs []models.Trx
	err := config.DB.Where("id_user = ?", IdUser).Find(&trxs).Error
	return trxs, err
}
