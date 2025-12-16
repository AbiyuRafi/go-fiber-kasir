package main

import (
	"kasir-app/config"
	"kasir-app/models"
	"kasir-app/routes"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()

	config.ConnectDB()
	config.DB.AutoMigrate(
		&models.User{},
		&models.Product{},
		&models.Order{},
	)

	routes.SetupRoutes(app)

	app.Listen(":3000")
}