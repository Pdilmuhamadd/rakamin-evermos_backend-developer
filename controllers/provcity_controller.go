package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

func fetchEmsifa(url string, target interface{}) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return json.NewDecoder(resp.Body).Decode(target)
}

func GetListProvinces(c *fiber.Ctx) error {
	var data interface{}
	err := fetchEmsifa("https://www.emsifa.com/api-wilayah-indonesia/api/provinces.json", &data)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to get data",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}

	return c.JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to get data",
		"errors":  nil,
		"data":    data,
	})
}

func GetListCities(c *fiber.Ctx) error {
	IdProv := c.Params("id_prov")
	var data interface{}
	url := fmt.Sprintf("https://www.emsifa.com/api-wilayah-indonesia/api/regencies/%s.json", IdProv)

	err := fetchEmsifa(url, &data)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to get data",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}
	return c.JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to get data",
		"errors":  nil,
		"data":    data,
	})
}

func GetDetailProvince(c *fiber.Ctx) error {
	IdProv := c.Params("id_prov")
	var data interface{}
	url := fmt.Sprintf("https://www.emsifa.com/api-wilayah-indonesia/api/province/%s.json", IdProv)

	err := fetchEmsifa(url, &data)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to get data",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}
	return c.JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to get data",
		"errors":  nil,
		"data":    data,
	})
}

func GetDetailCity(c *fiber.Ctx) error {
	IdCity := c.Params("id_city")
	var data interface{}
	url := fmt.Sprintf("https://www.emsifa.com/api-wilayah-indonesia/api/regency/%s.json", IdCity)

	err := fetchEmsifa(url, &data)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to get data",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}
	return c.JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to get data",
		"errors":  nil,
		"data":    data,
	})
}
