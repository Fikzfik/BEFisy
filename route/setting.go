package route

import (
	"fisybe/app/service"
	"fisybe/middleware"

	"github.com/gofiber/fiber/v2"
)

func RegisterSettingRoutes(api fiber.Router) {
	// SUBSCRIPTION
	sub := api.Group("/subscriptions", middleware.AuthRequired())
	sub.Get("/", service.GetAllSubscriptionTransactions)
	sub.Post("/", service.CreateSubscriptionTransaction)
	sub.Get("/:id", service.GetSubscriptionTransactionByID)
	sub.Put("/:id", service.UpdateSubscriptionTransaction)
	sub.Delete("/:id", service.DeleteSubscriptionTransaction)

	// SETTINGS
	sys := api.Group("/settings", middleware.AuthRequired(), middleware.AdminOnly())
	sys.Get("/", service.GetSystemSettings)
	sys.Post("/", service.CreateSystemSetting)
	sys.Get("/:key", service.GetSystemSettingByKey)
	sys.Put("/:key", service.UpdateSystemSetting)
	sys.Delete("/:key", service.DeleteSystemSetting)
}
