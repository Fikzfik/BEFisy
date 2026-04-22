package route

import (
	"fisybe/app/service"
	"fisybe/middleware"

	"github.com/gofiber/fiber/v2"
)

func RegisterInventoryRoutes(api fiber.Router) {
	inv := api.Group("/inventory", middleware.AuthRequired())
	inv.Get("/", service.GetAllInventoryItems)
	inv.Post("/", service.CreateInventoryItem)
	inv.Get("/:id", service.GetInventoryItemByID)
	inv.Put("/:id", service.UpdateInventoryItem)
	inv.Delete("/:id", service.DeleteInventoryItem)

	cat := api.Group("/categories", middleware.AuthRequired())
	cat.Get("/", service.GetAllCategories)
	cat.Post("/", service.CreateCategory)
	cat.Get("/:id", service.GetCategoryByID)
	cat.Put("/:id", service.UpdateCategory)
	cat.Delete("/:id", service.DeleteCategory)

	sup := api.Group("/suppliers", middleware.AuthRequired())
	sup.Get("/", service.GetAllSuppliers)
	sup.Post("/", service.CreateSupplier)
	sup.Get("/:id", service.GetSupplierByID)
	sup.Put("/:id", service.UpdateSupplier)
	sup.Delete("/:id", service.DeleteSupplier)

	borrow := api.Group("/borrow", middleware.AuthRequired())
	borrow.Get("/", service.GetAllBorrowRequests)
	borrow.Post("/", service.CreateBorrowRequest)
	borrow.Put("/:id/respond", service.RespondBorrowRequest)
}
