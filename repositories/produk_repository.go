package repositories

import (
	"github.com/Pdilmuhamadd/evermos-backend/config"
	"github.com/Pdilmuhamadd/evermos-backend/models"
)

func CreateProdukDenganFoto(produk *models.Produk, fotoUrl string) error {
	tx := config.DB.Begin()

	if err := tx.Create(produk).Error; err != nil {
		tx.Rollback()
		return err
	}

	foto := models.FotoProduk{
		IdProduk: produk.ID,
		Url:      fotoUrl,
	}

	if err := tx.Create(&foto).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func GetAllProduk(page int, limit int, search string) ([]models.Produk, int64, error) {
	var produk []models.Produk
	var total int64

	query := config.DB.Model(&models.Produk{})

	if search != "" {
		query = query.Where("nama_produk LIKE ?", "%"+search+"%")
	}

	query.Count(&total)

	offset := (page - 1) * limit
	err := query.Offset(offset).Limit(limit).Find(&produk).Error

	return produk, total, err
}
