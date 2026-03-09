package main

import (
	"github.com/SaikatDeb12/go-oauth/config"
	"github.com/SaikatDeb12/go-oauth/controllers"
	"github.com/gofiber/fiber/v3"
)

func main() {
	config.GoogleConfig()
	app := fiber.New()
	app.Get("/google_login", controllers.GoogleLogin)
	app.Get("/google_callback", controllers.GoogleCallback)
	app.Listen(":8080")
}
