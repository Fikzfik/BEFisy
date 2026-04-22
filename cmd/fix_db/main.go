package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

// This is a standalone migration script. Run separately with:
//   go run cmd/fix_db/main.go
func main() {
	dsn := "root:@tcp(localhost:3306)/fisy?parseTime=true"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	fmt.Println("Memulai update schema database...")

	userCols := []struct {
		Name string
		SQL  string
	}{
		{"avatar_url", "ALTER TABLE users ADD COLUMN avatar_url VARCHAR(255) AFTER phone"},
		{"otp_code", "ALTER TABLE users ADD COLUMN otp_code VARCHAR(10) AFTER avatar_url"},
		{"otp_expires_at", "ALTER TABLE users ADD COLUMN otp_expires_at DATETIME AFTER otp_code"},
		{"last_login", "ALTER TABLE users ADD COLUMN last_login DATETIME AFTER otp_expires_at"},
		{"status_fix", "ALTER TABLE users MODIFY COLUMN status ENUM('active','inactive','pending') DEFAULT 'pending'"},
	}

	for _, col := range userCols {
		var exists int
		checkQuery := fmt.Sprintf("SELECT count(*) FROM information_schema.columns WHERE table_schema = 'fisy' AND table_name = 'users' AND column_name = '%s'", col.Name)
		db.QueryRow(checkQuery).Scan(&exists)

		if exists == 0 {
			fmt.Printf("Menambahkan kolom: %s\n", col.Name)
			_, err := db.Exec(col.SQL)
			if err != nil {
				fmt.Printf("Gagal menambahkan %s: %v\n", col.Name, err)
			}
		} else {
			fmt.Printf("Kolom %s sudah ada.\n", col.Name)
		}
	}

	compCols := []struct {
		Name string
		SQL  string
	}{
		{"id_plan", "ALTER TABLE companies ADD COLUMN id_plan INT AFTER id_company"},
		{"plan_name", "ALTER TABLE companies ADD COLUMN plan_name VARCHAR(100) AFTER id_plan"},
		{"subscription_end", "ALTER TABLE companies ADD COLUMN subscription_end DATETIME AFTER storage_limit_mb"},
	}

	for _, col := range compCols {
		var exists int
		checkQuery := fmt.Sprintf("SELECT count(*) FROM information_schema.columns WHERE table_schema = 'fisy' AND table_name = 'companies' AND column_name = '%s'", col.Name)
		db.QueryRow(checkQuery).Scan(&exists)

		if exists == 0 {
			fmt.Printf("Menambahkan kolom: %s ke tabel companies\n", col.Name)
			_, err := db.Exec(col.SQL)
			if err != nil {
				fmt.Printf("Gagal menambahkan %s: %v\n", col.Name, err)
			}
		} else {
			fmt.Printf("Kolom %s sudah ada di tabel companies.\n", col.Name)
		}
	}

	otherCols := []struct {
		Table string
		Name  string
		SQL   string
	}{
		{"categories", "created_by", "ALTER TABLE categories ADD COLUMN created_by INT NULL AFTER icon"},
		{"inventory_items", "created_by", "ALTER TABLE inventory_items ADD COLUMN created_by INT NULL AFTER status"},
	}

	for _, col := range otherCols {
		var exists int
		checkQuery := fmt.Sprintf("SELECT count(*) FROM information_schema.columns WHERE table_schema = 'fisy' AND table_name = '%s' AND column_name = '%s'", col.Table, col.Name)
		db.QueryRow(checkQuery).Scan(&exists)

		if exists == 0 {
			fmt.Printf("Menambahkan kolom: %s ke tabel %s\n", col.Name, col.Table)
			_, err := db.Exec(col.SQL)
			if err != nil {
				fmt.Printf("Gagal menambahkan %s: %v\n", col.Name, err)
			}
		} else {
			fmt.Printf("Kolom %s sudah ada di tabel %s.\n", col.Name, col.Table)
		}
	}

	// Pastikan Role ada (1: Super Admin, 2: Admin, 3: User)
	roles := []struct {
		ID   int
		Name string
	}{
		{1, "Super Admin"},
		{2, "Admin"},
		{3, "User"},
	}

	for _, r := range roles {
		var count int
		db.QueryRow("SELECT COUNT(*) FROM roles WHERE id_role = ?", r.ID).Scan(&count)
		if count == 0 {
			fmt.Printf("Menambahkan Role ID %d (%s)...\n", r.ID, r.Name)
			_, err := db.Exec("INSERT INTO roles (id_role, name, description) VALUES (?, ?, ?)", r.ID, r.Name, r.Name+" description")
			if err != nil {
				// Mungkin ID tabrakan, coba update namanya saja jika ada ID-nya tapi beda
				db.Exec("UPDATE roles SET name = ? WHERE id_role = ?", r.Name, r.ID)
			}
		} else {
			db.Exec("UPDATE roles SET name = ? WHERE id_role = ?", r.Name, r.ID)
		}
	}

	fmt.Println("---")
	fmt.Println("Selesai! Sekarang silakan coba registrasi lagi.")
}
