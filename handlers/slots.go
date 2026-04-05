package handlers

import (
	"booking-system/db"
	"encoding/json"
	"net/http"
	"time"
)

func GetSlots(w http.ResponseWriter, r *http.Request) {
	coachID := r.URL.Query().Get("coach_id")
	dateStr := r.URL.Query().Get("date")

	if coachID == "" || dateStr == "" {
		http.Error(w, "Missing query params", http.StatusBadRequest)
		return
	}

	// 🔹 Convert date → weekday
	parsedDate, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		http.Error(w, "Invalid date format", http.StatusBadRequest)
		return
	}
	day := parsedDate.Weekday().String()

	// 🔹 Get availability
	query := `
	SELECT start_time, end_time 
	FROM availability 
	WHERE coach_id = ? AND LOWER(day) = LOWER(?)
	`

	rows, err := db.DB.Query(query, coachID, day)
	if err != nil {
		http.Error(w, "DB error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var slots []string

	for rows.Next() {
		var start, end time.Time
		rows.Scan(&start, &end)

		current := time.Date(parsedDate.Year(), parsedDate.Month(), parsedDate.Day(),
			start.Hour(), start.Minute(), 0, 0, time.UTC)

		endTime := time.Date(parsedDate.Year(), parsedDate.Month(), parsedDate.Day(),
			end.Hour(), end.Minute(), 0, 0, time.UTC)

		// 🔹 Generate 30-min slots
		for current.Before(endTime) {
			slots = append(slots, current.Format(time.RFC3339))
			current = current.Add(30 * time.Minute)
		}
	}

	// 🔹 Remove booked slots
	bookedMap := make(map[string]bool)

	bookedQuery := `
	SELECT datetime FROM bookings 
	WHERE coach_id = ? AND DATE(datetime) = ?
	`

	bookedRows, _ := db.DB.Query(bookedQuery, coachID, dateStr)
	defer bookedRows.Close()

	for bookedRows.Next() {
		var dt time.Time
		bookedRows.Scan(&dt)
		bookedMap[dt.Format(time.RFC3339)] = true
	}

	var availableSlots []string
	for _, slot := range slots {
		if !bookedMap[slot] {
			availableSlots = append(availableSlots, slot)
		}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(availableSlots)
}
