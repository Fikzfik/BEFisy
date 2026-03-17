package route

import (
	"fisybe/app/service"
	"fisybe/middleware"

	"github.com/gofiber/fiber/v2"
)

func RegisterAuthRoutes(api fiber.Router) {
	auth := api.Group("/auth")

	auth.Post("/login", service.Login)
	auth.Post("/register", service.Register)
	auth.Post("/verify-otp", service.VerifyOTP)
	auth.Get("/profile", middleware.AuthRequired(), service.Profile)
}
