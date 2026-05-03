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

	stok, _ := strconv.Atoi(c.FormValue("stok"))
	produk.Stok = stok
	IdCat, _ := strconv.Atoi(c.FormValue("id_category"))
	produk.IdCategory = uint(IdCat)

	file, err := c.FormFile("foto")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Foto Produk Wajib DiUpload",
		})
	}

	filename := fmt.Sprintf("%d-%s", IdUser, file.Filename)
	savePath := fmt.Sprintf("./public/uploads/%s", filename)

	if err := c.SaveFile(file, savePath); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Gagal Menyimpan Foto",
		})
	}

	fotoUrl := fmt.Sprintf("https://localhost:3000/public/uploads/%s", filename)

	if err := services.TambahProduk(IdUser, &produk, fotoUrl); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"status":  "success",
		"message": "Produk Dan Foto Berhasil Ditambahkan",
	})
}

func GetSemuaProduk(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	search := c.Query("search")

	produk, total, err := services.GetSemuaProduk(page, limit, search)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Gagal Mengambil Data Produk",
		})
	}

	return c.JSON(fiber.Map{
		"status": "success",
		"data":   produk,
		"meta": fiber.Map{
			"page":       page,
			"limit":      limit,
			"total_data": total,
		},
	})
}
