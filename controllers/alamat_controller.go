package controllers

import (
	"github.com/Pdilmuhamadd/evermos-backend/models"
	"github.com/Pdilmuhamadd/evermos-backend/services"
	"github.com/gofiber/fiber/v2"
)

func TambahAlamat(c *fiber.Ctx) error {
	IdUser := c.Locals("id_user").(uint)

	var request models.Alamat
	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Format Data Tidak Valid",
		})
	}

	if err := services.TambahAlamat(IdUser, &request); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Gagal Menambahkan Alamat",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"status":  "success",
		"message": "Alamat Berhasil Ditambahkan",
		"data":    request,
	})
}

func GetAlamat(c *fiber.Ctx) error {
	IdUser := c.Locals("id_user").(uint)

	alamat, err := services.GetAlamat(IdUser)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Gagal Mengambil Data Alamat",
		})
	}
	return c.JSON(fiber.Map{
		"status": "success",
		"data":   alamat,
	})
}
