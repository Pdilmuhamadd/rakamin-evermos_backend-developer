package main

import (
	"github.com/Pdilmuhamadd/evermos-backend/config"
	"github.com/Pdilmuhamadd/evermos-backend/routes"
	"github.com/gofiber/fiber/v2"
)

func main() {
	config.ConnectDB()

	app := fiber.New()

	app.Static("/public", "./public")

	routes.SetupRoutes(app)

	app.Listen(":3000")
}
