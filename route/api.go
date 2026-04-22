package route

import (
	"database/sql"

	"github.com/gofiber/fiber/v2"
)

// RegisterRoutes initializes all API routes to the Fiber app.
func RegisterRoutes(app *fiber.App, _ *sql.DB) {
	// ── Register Routes ───────────────────────────────────────
	api := app.Group("/api")

	RegisterAuthRoutes(api)
	RegisterCompanyRoutes(api)
	RegisterModuleRoutes(api)
	RegisterRoleRoutes(api)
	RegisterUserRoutes(api)
	RegisterInventoryRoutes(api)
	RegisterSettingRoutes(api)
	RegisterPlanRoutes(api)
	RegisterLogRoutes(api)
	RegisterBorrowRoutes(api)
}
