package route

import (
	"fisybe/app/service"
	"fisybe/middleware"

	"github.com/gofiber/fiber/v2"
)

func RegisterUserRoutes(api fiber.Router) {
	// Public routes
	api.Post("/users", service.CreateUser)

	// Protected routes
	user := api.Group("/users", middleware.AuthRequired())

	user.Get("/", service.GetAllUsers)
	user.Get("/:id", service.GetUserByID)
	user.Put("/:id", service.UpdateUser)
	user.Delete("/:id", service.DeleteUser)
}
