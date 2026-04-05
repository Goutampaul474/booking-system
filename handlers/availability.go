package handlers

import (
	"encoding/json"
	"net/http"
	"booking-system/db"
	"booking-system/models"
)

func SetAvailability(w http.ResponseWriter, r *http.Request) {
	var a models.Availability

	err := json.NewDecoder(r.Body).Decode(&a)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validation
	if a.CoachID == 0 || a.Day == "" || a.Start == "" || a.End == "" {
		http.Error(w, "Missing fields", http.StatusBadRequest)
		return
	}

	query := `
	INSERT INTO availability (coach_id, day, start_time, end_time)
	VALUES (?, ?, ?, ?)
	`

	_, err = db.DB.Exec(query, a.CoachID, a.Day, a.Start, a.End)
	if err != nil {
		http.Error(w, "Failed to insert availability", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Availability added successfully",
	})
}

func GetAvailability(w http.ResponseWriter, r *http.Request) {
	coachID := r.URL.Query().Get("coach_id")

	if coachID == "" {
		http.Error(w, "coach_id is required", http.StatusBadRequest)
		return
	}

	query := `
	SELECT coach_id, day, start_time, end_time 
	FROM availability 
	WHERE coach_id = ?
	`

	rows, err := db.DB.Query(query, coachID)
	if err != nil {
		http.Error(w, "DB error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var result []models.Availability

	for rows.Next() {
		var a models.Availability
		err := rows.Scan(&a.CoachID, &a.Day, &a.Start, &a.End)
		if err != nil {
			http.Error(w, "Scan error", http.StatusInternalServerError)
			return
		}
		result = append(result, a)
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}