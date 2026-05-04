package controllers

import (
	"fmt"
	"strconv"

	"github.com/Pdilmuhamadd/evermos-backend/models"
	"github.com/Pdilmuhamadd/evermos-backend/services"
	"github.com/gofiber/fiber/v2"
)

func TambahProduk(c *fiber.Ctx) error {
	IdUser := c.Locals("id_user").(uint)

	var produk models.Produk
	produk.NamaProduk = c.FormValue("nama_produk")
	produk.HargaReseller = c.FormValue("harga_reseller")
	produk.HargaKonsumen = c.FormValue("harga_konsumen")
	produk.Deskripsi = c.FormValue("deskripsi")
	produk.Stok, _ = strconv.Atoi(c.FormValue("stok"))
	IdCat, _ := strconv.Atoi(c.FormValue("category_id"))
	produk.IdCategory = uint(IdCat)

	var urls []string
	form, err := c.MultipartForm()
	if err == nil {
		files := form.File["photos"]
		for i, file := range files {
			filename := fmt.Sprintf("%d-%d-%s", IdUser, i, file.Filename)
			savePath := fmt.Sprintf("./public/uploads/%s", filename)
			c.SaveFile(file, savePath)
			urls = append(urls, fmt.Sprintf("http://localhost:8000/public/uploads/%s", filename))
		}
	}

	if err := services.TambahProduk(IdUser, &produk, urls); err != nil {
		return c.Status(400).JSON(fiber.Map{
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

func GetSemuaProduk(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	nama := c.Query("nama_produk", "")
	IdTCat := c.Query("id_category", "")
	IdToko := c.Query("id_toko", "")
	minHarga := c.Query("min_harga", "")
	maxHarga := c.Query("max_harga", "")

	produks, _ := services.GetSemuaProduk(page, limit, nama, IdTCat, IdToko, minHarga, maxHarga)

	return c.JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to GET data",
		"errors":  nil,
		"data": fiber.Map{
			"page":  page,
			"limit": limit,
			"data":  produks},
	})
}

func GetProdukByID(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	produk, err := services.GetProdukByID(uint(id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to GET data",
			"errors":  []string{"No Data Product"},
			"data":    nil,
		})
	}
	return c.JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to GET data",
		"errors":  nil,
		"data":    produk,
	})
}

func UpdateProduk(c *fiber.Ctx) error {
	IdUser := c.Locals("id_user").(uint)
	IdProduk, _ := strconv.Atoi(c.Params("id"))

	var data models.Produk
	data.NamaProduk = c.FormValue("nama_produk")
	data.HargaReseller = c.FormValue("harga_reseller")
	data.HargaKonsumen = c.FormValue("harga_konsumen")
	data.Deskripsi = c.FormValue("deskripsi")
	data.Stok, _ = strconv.Atoi(c.FormValue("stok"))

	if err := services.UpdateProduk(IdUser, uint(IdProduk), &data); err != nil {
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

func DeleteProduk(c *fiber.Ctx) error {
	IdUser := c.Locals("id_user").(uint)
	IdProduk, _ := strconv.Atoi(c.Params("id"))

	if err := services.DeleteProduk(IdUser, uint(IdProduk)); err != nil {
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
