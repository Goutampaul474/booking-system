package handlers

import (
	"encoding/json"
	"net/http"
	"booking-system/db"
	"booking-system/models"
)

func BookSlot(w http.ResponseWriter, r *http.Request) {
	var b models.Booking
	json.NewDecoder(r.Body).Decode(&b)

	tx, _ := db.DB.Begin()

	_, err := tx.Exec("INSERT INTO bookings (user_id, coach_id, datetime) VALUES (?, ?, ?)",
		b.UserID, b.CoachID, b.Datetime)

	if err != nil {
		tx.Rollback()
		http.Error(w, "Slot already booked", 400)
		return
	}

	tx.Commit()

	w.Write([]byte("Booked successfully"))
}

func GetBookings(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")

	rows, _ := db.DB.Query("SELECT coach_id, datetime FROM bookings WHERE user_id=?", userID)

	var result []models.Booking

	for rows.Next() {
		var b models.Booking
		rows.Scan(&b.CoachID, &b.Datetime)
		result = append(result, b)
	}

	json.NewEncoder(w).Encode(result)
}