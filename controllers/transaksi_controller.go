package controllers

import (
	"github.com/Pdilmuhamadd/evermos-backend/repositories"
	"github.com/Pdilmuhamadd/evermos-backend/services"

	"strconv"

	"github.com/gofiber/fiber/v2"
)

type TrxRequest struct {
	AlamatKirim uint                          `json:"alamat_kirim"`
	MethodBayar string                        `json:"method_bayar"`
	DetailTrx   []repositories.DetailTrxInput `json:"detail_trx"`
}

func BuatTransaksi(c *fiber.Ctx) error {
	IdUser := c.Locals("id_user").(uint)

	var request TrxRequest

	if err := c.BodyParser(&request); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to POST data",
			"errors":  []string{"Format data tidak valid"},
			"data":    nil,
		})
	}

	if len(request.DetailTrx) == 0 {
		return c.Status(400).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to POST data",
			"errors":  []string{"Keranjang belanja tidak boleh kosong"},
			"data":    nil,
		})
	}

	trxID, err := services.BuatTransaksiBaru(IdUser, request.AlamatKirim, request.MethodBayar, request.DetailTrx)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to POST data",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to POST data",
		"errors":  nil,
		"data":    trxID,
	})
}

func GetRiwayatTransaksi(c *fiber.Ctx) error {
	IdUser := c.Locals("id_user").(uint)

	trx, err := services.GetRiwayatTransaksi(IdUser)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to GET data",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}

	return c.JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to GET data",
		"errors":  nil,
		"data": fiber.Map{
			"data":  trx,
			"page":  0,
			"limit": 0,
		},
	})
}

func GetTrxByID(c *fiber.Ctx) error {
	IdUser := c.Locals("id_user").(uint)
	id, _ := strconv.Atoi(c.Params("id"))

	trx, err := services.GetTrxByID(uint(id), IdUser)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to GET data",
			"errors":  []string{"No Data Trx"},
			"data":    nil,
		})
	}

	return c.JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to GET data",
		"errors":  nil,
		"data":    trx,
	})
}
