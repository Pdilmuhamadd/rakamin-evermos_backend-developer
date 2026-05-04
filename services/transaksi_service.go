package services

import (
	"errors"
	"fmt"
	"time"

	"github.com/Pdilmuhamadd/evermos-backend/config"
	"github.com/Pdilmuhamadd/evermos-backend/models"
	"github.com/Pdilmuhamadd/evermos-backend/repositories"
)

func BuatTransaksiBaru(IdUser uint, IdAlamat uint, methodBayar string, detail []repositories.DetailTrxInput) (uint, error) {
	var alamat models.Alamat
	if err := config.DB.Where("id = ? AND id_user = ?", IdAlamat, IdUser).First(&alamat).Error; err != nil {
		return 0, errors.New("Alamat Tidak Valid Atau Tidak Sesuai")
	}

	kodeInvoice := fmt.Sprintf("INV-%s-%d", time.Now().Format("20050102990510"), IdUser)

	trx := models.Trx{
		IdUser:           IdUser,
		AlamatPengiriman: IdAlamat,
		KodeInvoice:      kodeInvoice,
		MethodBayar:      methodBayar,
		HargaTotal:       0,
	}

	return repositories.CreateTransaksi(&trx, detail)
}

func GetRiwayatTransaksi(IdUser uint) ([]models.Trx, error) {
	return repositories.GetTransaksiUser(IdUser)
}

func GetTrxByID(id uint, IdUser uint) (*models.Trx, error) {
	return repositories.GetTrxByID(id, IdUser)
}
