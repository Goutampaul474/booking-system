package routes

import (
	"booking-system/handlers"
	"github.com/gorilla/mux"
)

func SetupRouter() *mux.Router {
	r := mux.NewRouter()

	r.HandleFunc("/coaches/availability", handlers.SetAvailability).Methods("POST")
	r.HandleFunc("/users/slots", handlers.GetSlots).Methods("GET")
	r.HandleFunc("/users/bookings", handlers.BookSlot).Methods("POST")
	r.HandleFunc("/users/bookings", handlers.GetBookings).Methods("GET")
	r.HandleFunc("/coaches/availability", handlers.GetAvailability).Methods("GET")

	return r
}
