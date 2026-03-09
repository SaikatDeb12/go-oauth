package controllers

import (
	"github.com/SaikatDeb12/go-oauth/config"
	"github.com/gofiber/fiber/v3"
)

func GoogleLogin(c fiber.Ctx) error {
	// "randomstate" is called state, should always be non-empty string
	url := config.AppConfig.GoogleLoginConfig.AuthCodeURL("randomstate")
	return c.Redirect().To(url)
}
