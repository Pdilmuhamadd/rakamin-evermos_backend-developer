package routes

import (
	"github.com/Pdilmuhamadd/evermos-backend/controllers"
	"github.com/Pdilmuhamadd/evermos-backend/middlewares"
	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	api := app.Group("/api/v1")

	auth := api.Group("/auth")
	auth.Post("/register", controllers.Register)
	auth.Post("/login", controllers.Login)

	user := api.Group("/user", middlewares.Protected())
	user.Get("/", controllers.GetMyProfile)
	user.Put("/", controllers.UpdateMyProfile)

	user.Post("/alamat", controllers.TambahAlamat)
	user.Get("/alamat", controllers.GetAlamatKu)
	user.Get("/alamat/:id", controllers.GetAlamatByID)
	user.Put("/alamat/:id", controllers.UpdateAlamat)
	user.Delete("/alamat/:id", controllers.DeleteAlamat)

	toko := api.Group("/toko")
	toko.Get("/", controllers.GetAllToko)
	toko.Get("/my", middlewares.Protected(), controllers.GetMyToko)
	toko.Get(":id_toko", controllers.GetTokoByID)
	toko.Put("/:id_toko", middlewares.Protected(), controllers.UpdateMyToko)

	api.Get("/category", middlewares.Protected(), controllers.GetSemuaCategory)
	api.Get("/category/:id", middlewares.Protected(), controllers.GetCategoryByID)

	adminOnly := api.Group("/category", middlewares.Protected(), middlewares.AdminOnly())
	adminOnly.Post("/", controllers.TambahCategory)
	adminOnly.Put("/:id", controllers.UpdateCategory)
	adminOnly.Delete("/:id", controllers.DeleteCategory)

	api.Get("/product", controllers.GetSemuaProduk)
	api.Get("/product/:id", controllers.GetProdukByID)

	api.Post("/product", middlewares.Protected(), controllers.TambahProduk)
	api.Put("/product/:id", middlewares.Protected(), controllers.UpdateProduk)
	api.Delete("/product/:id", middlewares.Protected(), controllers.DeleteProduk)

	trx := api.Group("/trx", middlewares.Protected())
	trx.Post("/", controllers.BuatTransaksi)
	trx.Get("/", controllers.GetRiwayatTransaksi)
	trx.Get("/:id", controllers.GetTrxByID)

	provcity := api.Group("/provcity")
	provcity.Get("/listprovincies", controllers.GetListProvinces)
	provcity.Get("/listcities/:prov_id", controllers.GetListCities)
	provcity.Get("/detailprovince/:prov_id", controllers.GetDetailProvince)
	provcity.Get("/detailcity/:city_id", controllers.GetDetailCity)
}
