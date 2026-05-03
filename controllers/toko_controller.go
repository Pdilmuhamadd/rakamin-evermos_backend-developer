package controllers

import (
	"github.com/Pdilmuhamadd/evermos-backend/models"
	"github.com/Pdilmuhamadd/evermos-backend/services"
	"github.com/gofiber/fiber/v2"
)

func GetMyToko(c *fiber.Ctx) error {
	IdUser := c.Locals("id_user").(uint)

	toko, err := services.GetMyToko(IdUser)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "Toko Tidak Ditemukan",
		})
	}
	return c.JSON(fiber.Map{
		"status": "success",
		"data":   toko,
	})
}

func UpdateMyToko(c *fiber.Ctx) error {
	IdUser := c.Locals("id_user").(uint)

	var request models.Toko
	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Format Data Tidak Valid",
		})
	}

	toko, err := services.UpdateMyToko(IdUser, &request)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Gagal Update Toko",
		})
	}

	return c.JSON(fiber.Map{
		"status":  "success",
		"message": "Toko Berhasil Update",
		"data":    toko,
	})
}
