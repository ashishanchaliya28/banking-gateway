package handler

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
)

func HealthCheck(services map[string]string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var wg sync.WaitGroup
		var mu sync.Mutex
		results := make([]fiber.Map, 0, len(services))

		for name, url := range services {
			wg.Add(1)
			go func(n, u string) {
				defer wg.Done()
				start := time.Now()
				client := http.Client{Timeout: 3 * time.Second}
				resp, err := client.Get(fmt.Sprintf("%s/health", u))
				latency := time.Since(start)
				status := "healthy"
				if err != nil || resp.StatusCode != 200 {
					status = "unhealthy"
				}
				mu.Lock()
				results = append(results, fiber.Map{"name": n, "status": status, "latency": latency.String()})
				mu.Unlock()
			}(name, url)
		}
		wg.Wait()

		overall := "healthy"
		for _, r := range results {
			if r["status"] != "healthy" {
				overall = "degraded"
				break
			}
		}
		return c.JSON(fiber.Map{"status": overall, "services": results})
	}
}
