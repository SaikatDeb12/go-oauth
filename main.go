package main

import (
	"github.com/gofiber/fiber/v3"
)

func main() {
	app := fiber.New()
	// app.Post("/google_login", controllers.GoogleLogin)
	// app.Post("/google_callback", )
	app.Listen(":8080")
}
