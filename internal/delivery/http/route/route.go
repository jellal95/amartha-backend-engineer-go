package route

import (
	"test-amartha-backend-go-loan-api/internal/delivery/http"

	"github.com/gofiber/fiber/v2"
)

type RouteConfig struct {
	App            *fiber.App
	LoanController *http.LoanController
}

func (c *RouteConfig) Setup() {
	c.App.Get("/api/loans", c.LoanController.List)
	c.App.Post("/api/loans", c.LoanController.Create)
	c.App.Get("/api/loans/:id", c.LoanController.GetByID)
	c.App.Post("/api/loans/:id/approve", c.LoanController.Approve)
	c.App.Post("/api/loans/:id/invest", c.LoanController.Invest)
	c.App.Post("/api/loans/:id/disburse", c.LoanController.Disburse)
}
