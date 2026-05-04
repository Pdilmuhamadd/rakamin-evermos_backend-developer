package repositories

import (
	"strconv"

	"github.com/Pdilmuhamadd/evermos-backend/config"
	"github.com/Pdilmuhamadd/evermos-backend/models"
)

func CreateProduk(produk *models.Produk, fotos []string) error {
	tx := config.DB.Begin()

	if err := tx.Create(produk).Error; err != nil {
		tx.Rollback()
		return err
	}

	for _, url := range fotos {
		foto := models.FotoProduk{IdProduk: produk.ID, Url: url}
		if err := tx.Create(&foto).Error; err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit().Error
}

func GetAllProduk(page, limit int, nama string, IdToko, IdCat, minHarga, maxHarga string) ([]models.Produk, error) {
	var produks []models.Produk
	query := config.DB.Model(&models.Produk{}).Preload("Toko").Preload("Category").Preload("Photos")

	if nama != "" {
		query = query.Where("nama_produk LIKE ?", "%"+nama+"%")
	}
	if IdCat != "" {
		query = query.Where("id_category = ?", IdCat)
	}
	if IdToko != "" {
		query = query.Where("id_toko = ?", IdToko)
	}

	if minHarga != "" {
		min, _ := strconv.Atoi(minHarga)
		query = query.Where("CAST(harga_konsumen AS UNSIGNED) >= ?", min)
	}
	if maxHarga != "" {
		max, _ := strconv.Atoi(maxHarga)
		query = query.Where("CAST(harga_konsumen AS UNSIGNED) <= ?", max)
	}

	offset := (page - 1) * limit
	err := query.Offset(offset).Limit(limit).Find(&produks).Error
	return produks, err
}

func GetProdukByID(id uint) (*models.Produk, error) {
	var produk models.Produk
	if err := config.DB.Preload("Toko").Preload("Category").Preload("Photos").First(&produk, id).Error; err != nil {
		return nil, err
	}
	return &produk, nil
}

func UpdateProduk(produk *models.Produk) error {
	return config.DB.Save(produk).Error
}

func DeleteProduk(id uint) error {
	config.DB.Where("id_produk = ?", id).Delete(&models.FotoProduk{})
	return config.DB.Delete(&models.Produk{}, id).Error
}
