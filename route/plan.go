package route

import (
	"fisybe/app/service"

	"github.com/gofiber/fiber/v2"
)

func RegisterPlanRoutes(router fiber.Router) {
	plan := router.Group("/plans")
	plan.Get("/", service.GetAllPlans)
	plan.Get("/:id", service.GetPlanByID)
	plan.Post("/", service.CreatePlan)
	plan.Put("/:id", service.UpdatePlan)
}
