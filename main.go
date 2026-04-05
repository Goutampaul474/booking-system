package main

import (
	"booking-system/config"
	"booking-system/db"
	"booking-system/routes"
	"fmt"
	"net/http"
)

func main() {
	config.LoadConfig()
	db.InitDB()
	db.CreateTables()

	r := routes.SetupRouter()

	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", r)
}