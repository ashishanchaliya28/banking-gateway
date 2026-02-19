package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/proxy"
)

func ProxyTo(targetBase string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		url := targetBase + c.OriginalURL()
		c.Request().Header.Set("X-User-ID", c.Get("X-User-ID"))
		c.Request().Header.Set("X-User-Mobile", c.Get("X-User-Mobile"))
		c.Request().Header.Set("X-Request-ID", c.Get("X-Request-ID"))
		if err := proxy.Do(c, url); err != nil {
			return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"success": false, "error": "upstream unavailable"})
		}
		return nil
	}
}
