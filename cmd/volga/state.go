package main

import (
	reservations "example.com/volga-booking/internal/booking"
	"example.com/volga-booking/internal/storage"
)

func loadState(path string) (reservations.State, error) {
	var state reservations.State

	if err := storage.LoadJSON(path, &state); err == nil {
		return state, nil
	}

	var bookings []reservations.Booking
	if err := storage.LoadJSON(path, &bookings); err != nil {
		return reservations.State{}, err
	}

	state.Bookings = bookings
	return state, nil
}

func saveBookings(bookings []Booking, lastID int) error {
	state := reservations.State{
		LastID:   lastID,
		Bookings: bookings,
	}
	return storage.SaveJSON(bookingsFile, state)
}
