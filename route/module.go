package route

import (
	"fisybe/app/service"
	"fisybe/middleware"

	"github.com/gofiber/fiber/v2"
)

func RegisterModuleRoutes(api fiber.Router) {
	module := api.Group("/modules", middleware.AuthRequired())

	module.Get("/", service.GetAllModules)
	module.Post("/", service.CreateModule)
	module.Get("/:id", service.GetModuleByID)
	module.Put("/:id", service.UpdateModule)
	module.Delete("/:id", service.DeleteModule)
}
