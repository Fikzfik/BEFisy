package route

import (
	"fisybe/app/service"
	"fisybe/middleware"

	"github.com/gofiber/fiber/v2"
)

func RegisterRoleRoutes(api fiber.Router) {
	role := api.Group("/roles", middleware.AuthRequired())

	role.Get("/", service.GetAllRoles)
	role.Post("/", service.CreateRole)
	role.Get("/:id", service.GetRoleByID)
	role.Put("/:id", service.UpdateRole)
	role.Delete("/:id", service.DeleteRole)
}
