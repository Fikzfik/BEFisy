package route

import (
	"fisybe/app/service"
	"fisybe/middleware"

	"github.com/gofiber/fiber/v2"
)

func RegisterBorrowRoutes(api fiber.Router) {
	borrow := api.Group("/borrow", middleware.AuthRequired())

	borrow.Post("/", service.CreateBorrowRequest)
	borrow.Get("/", service.GetAllBorrowRequests)
	borrow.Put("/:id/status", middleware.AdminOnly(), service.UpdateBorrowStatus)
}
