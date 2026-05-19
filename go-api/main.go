package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"got-api/config"
	"got-api/handlers"
	"got-api/middleware"
)

func main() {
	config.Init()

	app := fiber.New()

	app.Use(cors.New())

	app.Post("/login", handlers.Login)

	app.Use(middleware.JWT())

	app.Post("/api/qr", handlers.QRDecompose)

	log.Fatal(app.Listen(":" + config.AppConfig.Port))
}