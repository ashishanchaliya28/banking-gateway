package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/banking-superapp/gateway/config"
	"github.com/banking-superapp/gateway/handler"
	"github.com/banking-superapp/gateway/middleware"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	fiberlogger "github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	cfg := config.Load()

	app := fiber.New(fiber.Config{
		AppName:      cfg.ServiceName,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	})

	app.Use(recover.New())
	app.Use(fiberlogger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization, X-Request-ID",
	}))

	services := map[string]string{
		"auth":         cfg.AuthServiceURL,
		"accounts":     cfg.AccountsServiceURL,
		"payments":     cfg.PaymentsServiceURL,
		"upi":          cfg.UPIServiceURL,
		"deposits":     cfg.DepositsServiceURL,
		"loans":        cfg.LoansServiceURL,
		"wealth":       cfg.WealthServiceURL,
		"rewards":      cfg.RewardsServiceURL,
		"profile":      cfg.ProfileServiceURL,
		"notification": cfg.NotificationServiceURL,
		"rm":           cfg.RMServiceURL,
		"analytics":    cfg.AnalyticsServiceURL,
	}

	app.Get("/health", handler.HealthCheck(services))

	// Auth routes — no JWT required
	app.All("/v1/auth/*", handler.ProxyTo(cfg.AuthServiceURL))

	// JWT-protected routes
	jwt := middleware.JWTAuth(cfg.JWTPublicKey)
	app.All("/v1/accounts/*", jwt, handler.ProxyTo(cfg.AccountsServiceURL))
	app.All("/v1/payments/*", jwt, handler.ProxyTo(cfg.PaymentsServiceURL))
	app.All("/v1/upi/*", jwt, handler.ProxyTo(cfg.UPIServiceURL))
	app.All("/v1/deposits/*", jwt, handler.ProxyTo(cfg.DepositsServiceURL))
	app.All("/v1/loans/*", jwt, handler.ProxyTo(cfg.LoansServiceURL))
	app.All("/v1/wealth/*", jwt, handler.ProxyTo(cfg.WealthServiceURL))
	app.All("/v1/rewards/*", jwt, handler.ProxyTo(cfg.RewardsServiceURL))
	app.All("/v1/profile/*", jwt, handler.ProxyTo(cfg.ProfileServiceURL))
	app.All("/v1/notifications/*", jwt, handler.ProxyTo(cfg.NotificationServiceURL))
	app.All("/v1/rm/*", jwt, handler.ProxyTo(cfg.RMServiceURL))
	app.All("/v1/analytics/*", jwt, handler.ProxyTo(cfg.AnalyticsServiceURL))

	app.Use(func(c *fiber.Ctx) error {
		return c.Status(404).JSON(fiber.Map{"success": false, "error": "route not found"})
	})

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		if err := app.Listen(fmt.Sprintf(":%s", cfg.Port)); err != nil {
			log.Printf("Server error: %v", err)
		}
	}()
	log.Printf("%s started on :%s", cfg.ServiceName, cfg.Port)
	<-quit
	app.ShutdownWithTimeout(10 * time.Second)
}
