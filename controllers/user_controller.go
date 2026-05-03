package controllers

import (
	"github.com/Pdilmuhamadd/evermos-backend/models"
	"github.com/Pdilmuhamadd/evermos-backend/services"
	"github.com/gofiber/fiber/v2"
)

func GetMyProfile(c *fiber.Ctx) error {
	IdUser := c.Locals("id_user").(uint)

	user, err := services.GetProfile(IdUser)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "User Tidak Ditemukan",
		})
	}
	return c.JSON(fiber.Map{
		"status": "success",
		"data":   user,
	})
}

func UpdateMyProfile(c *fiber.Ctx) error {
	IdUser := c.Locals("id_user").(uint)

	var request models.User
	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Format Data Tidak Valid",
		})
	}

	updatedUser, err := services.UpdateProfile(IdUser, &request)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Gagal Update Profile",
		})
	}
	return c.JSON(fiber.Map{
		"status":  "success",
		"message": "Profile Berhasil Diupdate",
		"data":    updatedUser,
	})
}
