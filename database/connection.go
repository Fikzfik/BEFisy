package database

import (
    "database/sql"
    "fmt"
    "log"
    "fisybe/config"

    _ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB    // Variabel global untuk koneksi database

// ConnectDB menghubungkan ke MySQL dan menginisialisasi variabel DB
func ConnectDB() {
    host := config.GetEnv("DB_HOST", "localhost")
    port := config.GetEnv("DB_PORT", "3306")
    user := config.GetEnv("DB_USER", "root")
    pass := config.GetEnv("DB_PASS", "")
    name := config.GetEnv("DB_NAME", "fisy")

    // DSN format for MySQL: user:password@tcp(host:port)/dbname
    dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true", user, pass, host, port, name)

    db, err := sql.Open("mysql", dsn)
    if err != nil {
        log.Fatalf(" Gagal konek MySQL: %v", err)
    }

    if err := db.Ping(); err != nil {
        log.Fatalf(" MySQL tidak merespon: %v", err)
    }

    fmt.Println(" Berhasil konek MySQL!")

    DB = db
}
