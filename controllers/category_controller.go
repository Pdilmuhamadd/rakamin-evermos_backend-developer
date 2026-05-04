package controllers

import (
	"strconv"

	"github.com/Pdilmuhamadd/evermos-backend/models"
	"github.com/Pdilmuhamadd/evermos-backend/services"
	"github.com/gofiber/fiber/v2"
)

func TambahCategory(c *fiber.Ctx) error {
	var request models.Category
	if err := c.BodyParser(&request); err != nil {
		return c.Status(401).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to POST data",
			"errors":  []string{"Unauthorized"},
			"data":    nil,
		})
	}
	if err := services.TambahCategory(&request); err != nil {
		return c.Status(401).JSON(fiber.Map{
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
		"data":    request.ID,
	})
}

func GetSemuaCategory(c *fiber.Ctx) error {
	categories, err := services.GetSemuaCategory()
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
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
		"data":    categories,
	})
}

func GetCategoryByID(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	category, err := services.GetCategoryByID(uint(id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to GET data",
			"errors":  []string{"No Data Category"},
			"data":    nil,
		})
	}

	return c.JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to GET data",
		"errors":  nil,
		"data":    category,
	})
}

func UpdateCategory(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	var request models.Category
	c.BodyParser(&request)

	if err := services.UpdateCategory(uint(id), request.NamaCategory); err != nil {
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

func DeleteCategory(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	if err := services.DeleteCategory(uint(id)); err != nil {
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
