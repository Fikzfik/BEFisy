package middleware

import (
	"fisybe/helper"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// AuthRequired ensures a valid JWT token is present in the Authorization header
func AuthRequired() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Missing Authorization header. Expected 'Bearer <token>'",
			})
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Invalid Authorization header format",
			})
		}

		tokenStr := parts[1]
		claims, err := helper.ValidateToken(tokenStr)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Invalid or expired JWT token",
			})
		}

		// Store user info in context
		c.Locals("user_id", claims.UserID)
		c.Locals("company_id", claims.CompanyID)
		c.Locals("role_id", claims.RoleID)

		return c.Next()
	}
}

// AdminOnly allows access for Super Admin (1) and Admin (2)
func AdminOnly() fiber.Handler {
	return func(c *fiber.Ctx) error {
		roleID, _ := c.Locals("role_id").(uint)
		
		// 1: Super Admin, 2: Admin
		if roleID != 1 && roleID != 2 {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "Forbidden, admin access only",
			})
		}
		
		return c.Next()
	}
}
