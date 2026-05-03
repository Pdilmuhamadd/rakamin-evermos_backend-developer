package routes

import (
	"github.com/Pdilmuhamadd/evermos-backend/controllers"
	"github.com/Pdilmuhamadd/evermos-backend/middlewares"
	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	api := app.Group("/api")

	auth := api.Group("/auth")
	auth.Post("/register", controllers.Register)
	auth.Post("/login", controllers.Login)

	protected := api.Group("/", middlewares.Protected())

	protected.Get("/users/my-profile", controllers.GetMyProfile)
	protected.Put("/users/my-profile", controllers.UpdateMyProfile)

	protected.Get("/toko/my-toko", controllers.GetMyToko)
	protected.Put("/toko/my-toko", controllers.UpdateMyToko)

	protected.Post("/alamat", controllers.TambahAlamat)
	protected.Get("/alamat", controllers.GetAlamat)

	api.Get("/category", controllers.GetSemuaCategory)

	adminOnly := api.Group("/admin", middlewares.Protected(), middlewares.AdminOnly())
	adminOnly.Post("/category", controllers.TambahCategory)

	api.Get("/produk", controllers.GetSemuaProduk)
	protected.Post("/produk", controllers.TambahProduk)

	protected.Post("/transaksi", controllers.BuatTransaksi)
	protected.Get("/transaksi", controllers.GetRiwayatTransaksi)
}
