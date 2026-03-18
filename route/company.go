package route

import (
	"fisybe/app/service"
	"fisybe/middleware"

	"github.com/gofiber/fiber/v2"
)

func RegisterCompanyRoutes(api fiber.Router) {
	company := api.Group("/companies", middleware.AuthRequired())

	company.Get("/", service.GetAllCompanies)
	company.Post("/", service.CreateCompany)
	company.Post("/activate-trial", service.ActivateTrial)
	company.Post("/update-subscription", service.UpdateSubscription)
	company.Get("/:id", service.GetCompanyByID)
	company.Put("/:id", service.UpdateCompany)
	company.Delete("/:id", service.DeleteCompany)
}
