package config

import (
	"log"

	"github.com/Pdilmuhamadd/evermos-backend/models"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	dsn := "root:@tcp(127.0.0.1:3306)/evermos_db?charset=utf8mb4&parseTime=True&loc=Local"

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatal("Gagal Terhubung ke Database MySQL :", err)
	}

	log.Println("Berhasil Terhubung ke Database MySQL!!!")

	err = DB.AutoMigrate(
		&models.Alamat{},
		&models.Category{},
		&models.DetailTrx{},
		&models.FotoProduk{},
		&models.LogProduk{},
		&models.Produk{},
		&models.Toko{},
		&models.Trx{},
		&models.User{},
	)
	if err != nil {
		log.Fatal("Gagal melakukan migrasi database: ", err)
	}

	log.Println("Migrasi database Berhasil")
}
