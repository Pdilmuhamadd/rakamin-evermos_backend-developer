package controllers

import (
	"github.com/Pdilmuhamadd/evermos-backend/repositories"
	"github.com/Pdilmuhamadd/evermos-backend/services"

	"github.com/gofiber/fiber/v2"
)

func BuatTransaksi(c *fiber.Ctx) error {
	IdUser := c.Locals("id_user").(uint)

	var request struct {
		AlamatPengiriman uint                          `json:"alamat_pengiriman"`
		MethodBayar      string                        `json:"method_bayar"`
		Keranjang        []repositories.KeranjangInput `json:"keranjang"`
	}

	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Format Data Tidak Valid",
		})
	}

	if len(request.Keranjang) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Keranjang Belanja Tidak Boleh Kosong",
		})
	}

	err := services.BuatTransaksiBaru(IdUser, request.AlamatPengiriman, request.MethodBayar, request.Keranjang)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"status":  "success",
		"message": "Transaksi Berhasil Dibuat",
	})
}

func GetRiwayatTransaksi(c *fiber.Ctx) error {
	IdUser := c.Locals("id_user").(uint)

	trx, err := services.GetRiwayatTransaksi(IdUser)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Gagal Mengambil Riwayat Transaksi",
		})
	}

	return c.JSON(fiber.Map{
		"status": "success",
		"data":   trx,
	})
}
