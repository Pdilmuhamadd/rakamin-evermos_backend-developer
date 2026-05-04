package controllers

import (
	"fmt"
	"strconv"

	"github.com/Pdilmuhamadd/evermos-backend/models"
	"github.com/Pdilmuhamadd/evermos-backend/services"
	"github.com/gofiber/fiber/v2"
)

func GetMyToko(c *fiber.Ctx) error {
	IdUser := c.Locals("id_user").(uint)

	toko, err := services.GetMyToko(IdUser)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"status":  false,
			"message": "Failed",
			"errors":  []string{"Toko tidak ditemukan"},
			"data":    nil,
		})
	}
	return c.JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to GET data",
		"errors":  nil,
		"data":    toko,
	})
}

func GetTokoByID(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id_toko"))
	toko, err := services.GetTokoByID(uint(id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to GET data",
			"errors":  []string{"Toko tidak ditemukan"},
			"data":    nil,
		})
	}
	return c.JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to GET data",
		"errors":  nil,
		"data":    toko,
	})
}

func GetAllToko(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	tokos, _ := services.GetAllToko(page, limit)

	return c.JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to GET data",
		"errors":  nil,
		"data": fiber.Map{
			"page":  page,
			"limit": limit,
			"data":  tokos,
		},
	})
}

func UpdateMyToko(c *fiber.Ctx) error {
	IdUser := c.Locals("id_user").(uint)
	IdToko, _ := strconv.Atoi(c.Params("id_toko"))

	tokoLama, err := services.GetTokoByID(uint(IdToko))
	if err != nil || tokoLama.IdUser != IdUser {
		return c.Status(403).JSON(fiber.Map{
			"status":  false,
			"message": "Failed",
			"errors":  []string{"Bukan toko anda"},
			"data":    nil,
		})
	}

	var dataUpdate models.Toko
	dataUpdate.NamaToko = c.FormValue("nama_toko")

	file, err := c.FormFile("photo")
	if err == nil {
		filename := fmt.Sprintf("%d-toko-%s", IdUser, file.Filename)
		savePath := fmt.Sprintf("./public/uploads/%s", filename)
		c.SaveFile(file, savePath)
		dataUpdate.UrlFoto = fmt.Sprintf("http://localhost:8000/public/uploads/%s", filename)
	}

	if _, err := services.UpdateMyToko(IdUser, &dataUpdate); err != nil {
		return c.Status(500).JSON(fiber.Map{
			"status":  false,
			"message": "Failed",
			"errors":  []string{"Gagal update"},
			"data":    nil,
		})
	}

	return c.JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to UPDATE data",
		"errors":  nil,
		"data":    "Update toko succeed",
	})
}
