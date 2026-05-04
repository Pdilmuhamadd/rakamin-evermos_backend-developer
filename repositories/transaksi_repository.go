package repositories

import (
	"strconv"

	"github.com/Pdilmuhamadd/evermos-backend/config"
	"github.com/Pdilmuhamadd/evermos-backend/models"
)

type DetailTrxInput struct {
	IdProduk  uint `json:"product_id"`
	Kuantitas int  `json:"kuantitas"`
}

func CreateTransaksi(trx *models.Trx, detail []DetailTrxInput) (uint, error) {
	tx := config.DB.Begin()

	if err := tx.Create(trx).Error; err != nil {
		tx.Rollback()
		return 0, err
	}

	for _, item := range detail {
		var produk models.Produk
		if err := tx.First(&produk, item.IdProduk).Error; err != nil {
			tx.Rollback()
			return 0, err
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
			return 0, err
		}

		harga, _ := strconv.Atoi(produk.HargaKonsumen)
		subTotal := harga * item.Kuantitas

		dt := models.DetailTrx{
			IdTrx:       trx.ID,
			IdLogProduk: logProduk.ID,
			IdToko:      produk.IdToko,
			Kuantitas:   item.Kuantitas,
			HargaTotal:  subTotal,
		}
		if err := tx.Create(&dt).Error; err != nil {
			tx.Rollback()
			return 0, err
		}

		trx.HargaTotal += subTotal
	}

	if err := tx.Save(trx).Error; err != nil {
		tx.Rollback()
		return 0, err
	}

	return trx.ID, tx.Commit().Error
}

func GetTransaksiUser(IdUser uint) ([]models.Trx, error) {
	var trxs []models.Trx
	err := config.DB.Where("id_user = ?", IdUser).Find(&trxs).Error
	return trxs, err
}

func GetTrxByID(id uint, IdUser uint) (*models.Trx, error) {
	var trx models.Trx
	if err := config.DB.Where("id = ? AND id_user = ?", id, IdUser).First(&trx).Error; err != nil {
		return nil, err
	}
	return &trx, nil
}
