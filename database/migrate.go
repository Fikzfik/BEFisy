package database

import (
	"database/sql"
	"fisybe/helper"
	"fmt"
	"log"
)

// Seed menginisialisasi data default ke dalam database
func Seed(DB *sql.DB) {
	fmt.Println("Memulai proses seeding database...")

	// 1. Bersihkan data lama (opsional, hati-hati jika di produksi)
	// DB.Exec("SET FOREIGN_KEY_CHECKS = 0")
	// DB.Exec("TRUNCATE TABLE users")
	// DB.Exec("TRUNCATE TABLE roles")
	// DB.Exec("TRUNCATE TABLE plans")
	// DB.Exec("SET FOREIGN_KEY_CHECKS = 1")

	// 2. Insert Plans
	var countPlans int
	DB.QueryRow("SELECT COUNT(*) FROM plans").Scan(&countPlans)
	if countPlans == 0 {
		_, err := DB.Exec(`
			INSERT INTO plans (id_plan, name, price, max_user, storage_limit_mb, description) VALUES 
			(1, 'Free', 0.00, 3, 50, 'Free plan for testing'),
			(2, 'Starter', 9.99, 5, 200, 'Small business plan'),
			(3, 'Business', 29.99, 20, 1000, 'Growing business plan'),
			(4, 'Enterprise', 99.99, 100, 10000, 'Large scale business')
		`)
		if err != nil {
			log.Printf("Gagal seed plans: %v", err)
		} else {
			fmt.Println("Seed plans berhasil.")
		}
	}

	// 3. Insert Roles
	var countRoles int
	DB.QueryRow("SELECT COUNT(*) FROM roles").Scan(&countRoles)
	if countRoles == 0 {
		_, err := DB.Exec(`
			INSERT INTO roles (id_role, name, description) VALUES 
			(1, 'Super Admin', 'System Owner'),
			(2, 'Admin', 'Company Administrator'),
			(3, 'User', 'Regular Employee')
		`)
		if err != nil {
			log.Printf("Gagal seed roles: %v", err)
		} else {
			fmt.Println("Seed roles berhasil.")
		}
	}

	// 4. Insert Modules
	var countModules int
	DB.QueryRow("SELECT COUNT(*) FROM modules").Scan(&countModules)
	if countModules == 0 {
		_, err := DB.Exec(`
			INSERT INTO modules (name, description, icon) VALUES 
			('Inventory', 'Manage items and stock', 'package'),
			('Suppliers', 'Manage suppliers', 'truck'),
			('Reports', 'View business reports', 'bar-chart'),
			('Settings', 'System settings', 'settings')
		`)
		if err != nil {
			log.Printf("Gagal seed modules: %v", err)
		} else {
			fmt.Println("Seed modules berhasil.")
		}
	}

	// 5. Insert Admin User (dengan password ter-hash)
	var countUsers int
	DB.QueryRow("SELECT COUNT(*) FROM users WHERE email = 'admin@fisy.com'").Scan(&countUsers)
	if countUsers == 0 {
		hashedPassword, _ := helper.HashPassword("admin123")
		_, err := DB.Exec(`
			INSERT INTO users (id_role, name, email, password, status) 
			VALUES (1, 'Admin Fisy', 'admin@fisy.com', ?, 'active')
		`, hashedPassword)
		if err != nil {
			log.Printf("Gagal seed admin user: %v", err)
		} else {
			fmt.Println("Seed admin user berhasil (Email: admin@fisy.com, Pass: admin123).")
		}
	}

	fmt.Println("Proses seeding selesai!")
}
