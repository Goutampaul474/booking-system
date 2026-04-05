package db

import (
	"database/sql"
	"fmt"
	"log"

	"booking-system/config"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

// 🔹 Build DSN safely (handles empty password)
func buildDSN(withDB bool) string {
	cfg := config.AppConfig

	var base string
	if cfg.DBPass == "" {
		base = fmt.Sprintf("%s@tcp(%s:%s)/",
			cfg.DBUser,
			cfg.DBHost,
			cfg.DBPort,
		)
	} else {
		base = fmt.Sprintf("%s:%s@tcp(%s:%s)/",
			cfg.DBUser,
			cfg.DBPass,
			cfg.DBHost,
			cfg.DBPort,
		)
	}

	if withDB {
		return base + cfg.DBName + "?parseTime=true"
	}
	return base
}

// 🔹 Initialize DB (create DB if not exists)
func InitDB() {
	var err error

	// Connect without DB first
	tempDB, err := sql.Open("mysql", buildDSN(false))
	if err != nil {
		log.Fatal("❌ DB connection failed:", err)
	}

	// Create DB if not exists
	_, err = tempDB.Exec("CREATE DATABASE IF NOT EXISTS " + config.AppConfig.DBName)
	if err != nil {
		log.Fatal("❌ Failed to create database:", err)
	}

	tempDB.Close()

	// Connect to actual DB
	DB, err = sql.Open("mysql", buildDSN(true))
	if err != nil {
		log.Fatal("❌ DB connection failed:", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatal("❌ DB ping failed:", err)
	}

	log.Println("✅ Connected to database")
}

// 🔹 Create Tables
func CreateTables() {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS availability (
			id INT AUTO_INCREMENT PRIMARY KEY,
			coach_id INT,
			day VARCHAR(20),
			start_time TIME,
			end_time TIME
		);`,
		`CREATE TABLE IF NOT EXISTS bookings (
			id INT AUTO_INCREMENT PRIMARY KEY,
			user_id INT,
			coach_id INT,
			datetime DATETIME,
			UNIQUE(coach_id, datetime)
		);`,
	}

	for _, q := range queries {
		_, err := DB.Exec(q)
		if err != nil {
			log.Fatal("❌ Table creation failed:", err)
		}
	}

	log.Println("✅ Tables ready")
}