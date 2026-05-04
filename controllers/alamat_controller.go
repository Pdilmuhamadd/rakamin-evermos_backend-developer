package controllers

import (
	"strconv"

	"github.com/Pdilmuhamadd/evermos-backend/models"
	"github.com/Pdilmuhamadd/evermos-backend/services"
	"github.com/gofiber/fiber/v2"
)

func TambahAlamat(c *fiber.Ctx) error {
	IdUser := c.Locals("id_user").(uint)
	var request models.Alamat
	if err := c.BodyParser(&request); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status":  false,
			"message": "Failed",
			"errors":  []string{"Format salah"},
			"data":    nil,
		})
	}

	if err := services.TambahAlamat(IdUser, &request); err != nil {
		return c.Status(500).JSON(fiber.Map{
			"status":  false,
			"message": "Failed",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}

	return c.JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to POST data",
		"errors":  nil,
		"data":    1,
	})
}

func GetAlamatKu(c *fiber.Ctx) error {
	IdUser := c.Locals("id_user").(uint)
	alamat, err := services.GetAlamatKu(IdUser)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"status":  false,
			"message": "Failed",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}

	return c.JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to GET data",
		"errors":  nil,
		"data":    alamat,
	})
}

func GetAlamatByID(c *fiber.Ctx) error {
	IdUser := c.Locals("id_user").(uint)
	id, _ := strconv.Atoi(c.Params("id"))
	alamat, err := services.GetAlamatByID(uint(id), IdUser)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to GET data",
			"errors":  []string{"record not found"},
			"data":    nil,
		})
	}

	return c.JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to GET data",
		"errors":  nil,
		"data":    alamat,
	})
}

func UpdateAlamat(c *fiber.Ctx) error {
	IdUser := c.Locals("id_user").(uint)
	id, _ := strconv.Atoi(c.Params("id"))
	var request models.Alamat
	c.BodyParser(&request)

	if err := services.UpdateAlamat(uint(id), IdUser, &request); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to GET data",
			"errors":  []string{"record not found"},
			"data":    nil,
		})
	}
	return c.JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to GET data",
		"errors":  nil,
		"data":    "",
	})
}

func DeleteAlamat(c *fiber.Ctx) error {
	IdUser := c.Locals("id_user").(uint)
	id, _ := strconv.Atoi(c.Params("id"))
	if err := services.DeleteAlamat(uint(id), IdUser); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to GET data",
			"errors":  []string{"record not found"},
			"data":    nil,
		})
	}
	return c.JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to GET data",
		"errors":  nil,
		"data":    "",
	})
}
