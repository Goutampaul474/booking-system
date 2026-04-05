package models

import "time"

type Availability struct {
	CoachID int    `json:"coach_id"`
	Day     string `json:"day"`
	Start   string `json:"start_time"`
	End     string `json:"end_time"`
}

type Booking struct {
	UserID   int       `json:"user_id"`
	CoachID  int       `json:"coach_id"`
	Datetime time.Time `json:"datetime"`
}