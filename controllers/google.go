package controllers

import (
	"context"
	"io"
	"net/http"

	"github.com/SaikatDeb12/go-oauth/config"
	"github.com/gofiber/fiber/v3"
)

func GoogleLogin(c fiber.Ctx) error {
	// "randomstate" is called state, should always be non-empty string
	url := config.AppConfig.GoogleLoginConfig.AuthCodeURL("randomstate")
	return c.Redirect().To(url)
}

func GoogleCallback(c fiber.Ctx) error {
	state := c.Query("state")
	if state != "randomstate" {
		return c.Status(400).SendString("state doesn't match\n")
	}
	code := c.Query("code")
	token, err := config.AppConfig.GoogleLoginConfig.Exchange(context.Background(), code)
	if err != nil {
		return c.Status(500).SendString("Code token exchange failed")
	}

	res, err := http.Get(
		"https://www.googleapis.com/oauth2/v2/userinfo?access_token=" + token.AccessToken,
	)
	if err != nil {
		return c.Status(500).SendString("User data fetch failed")
	}

	defer res.Body.Close()

	userData, err := io.ReadAll(res.Body)
	if err != nil {
		return c.Status(500).SendString("JSON parsing failed")
	}

	return c.Send(userData)
}
