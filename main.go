package main

import (
	"fisybe/config"
	"fisybe/database"
	"fisybe/route"
	"log"
	"github.com/gofiber/fiber/v2/middleware/cors"
	fiberSwagger "github.com/swaggo/fiber-swagger"
)

// @title Sistem Pelaporan Prestasi Mahasiswa API
// @version 1.0
// @description Backend untuk sistem pelaporan prestasi mahasiswa sesuai SRS.
// @contact.name Pengembang Backend
// @host localhost:3000
// @BasePath /api/v1
// @schemes http
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	config.LoadEnv()
	config.InitLogger()

	database.ConnectDB()
	database.Seed(database.DB)
	// database.ConnectMongoDB()
	// database.AutoMigrate()
	// database.MigrateTesting(database.DB) // uncomment jika perlu

	app := config.NewApp()
	allowedOrigins := config.GetEnv("ALLOWED_ORIGINS", "http://localhost:5173,http://localhost:8080")
	app.Use(cors.New(cors.Config{
		AllowOrigins: allowedOrigins,
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		// AllowCredentials: true, // aktifkan jika butuh cookies/credentials
	}))

	route.RegisterRoutes(app, database.DB)
	app.Static("/static", "./uploads")
	app.Get("/swagger/*", fiberSwagger.WrapHandler)
	port := config.GetEnv("APP_PORT", "3000")
	if err := app.Listen(":" + port); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}
