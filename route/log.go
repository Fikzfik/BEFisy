package route

import (
	"fisybe/app/service"
	"fisybe/middleware"

	"github.com/gofiber/fiber/v2"
)

func RegisterLogRoutes(api fiber.Router) {
	log := api.Group("/logs", middleware.AuthRequired())

	log.Get("/", service.GetAllLogs)
	log.Post("/", service.LogActivity)
	log.Get("/:id", service.GetLogByID)
	log.Get("/company", service.GetLogsByCompany)
}
