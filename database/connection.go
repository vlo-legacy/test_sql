package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var DB *sql.DB

// InitDB initializes the database connection
func InitDB() {
	var err error

	// Get database configuration from environment variables
	host := getEnv("DB_HOST", "172.30.32.17")
	port := getEnv("DB_PORT", "5002")
	user := getEnv("DB_USER", "postgres")
	password := getEnv("DB_PASSWORD", "kynguyenx")
	dbname := getEnv("DB_NAME", "vlo_contact")
	sslmode := getEnv("DB_SSLMODE", "disable")

	// Create connection string
	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbname, sslmode)

	// Open database connection
	DB, err = sql.Open("pgx", psqlInfo)
	if err != nil {
		log.Fatal("Failed to open database connection:", err)
	}

	// Test the connection
	if err = DB.Ping(); err != nil {
		log.Fatal("Failed to ping database:", err)
	}

	log.Println("Database connection established successfully")
}

// CloseDB closes the database connection
func CloseDB() {
	if DB != nil {
		DB.Close()
	}
}

// getEnv gets environment variable with default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
