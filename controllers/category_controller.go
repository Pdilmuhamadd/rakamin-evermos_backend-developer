package controllers

import (
	"github.com/Pdilmuhamadd/evermos-backend/models"
	"github.com/Pdilmuhamadd/evermos-backend/services"
	"github.com/gofiber/fiber/v2"
)

func TambahCategory(c *fiber.Ctx) error {
	var request models.Category
	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Format Data Tidak Valid",
		})
	}

	if err := services.TambahCategory(&request); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Gagal Menambahkan Kategori",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"status":  "success",
		"message": "Kategori Berhasil Ditambahkan",
		"data":    request,
	})
}

func GetSemuaCategory(c *fiber.Ctx) error {
	categories, err := services.GetSemuaCategory()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Gagal Mengambil Data Kategori",
		})
	}

	return c.JSON(fiber.Map{
		"status": "success",
		"data":   categories,
	})
}
