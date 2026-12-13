package main

import (
	"errors"
	"fmt"

	reservations "example.com/volga-booking/internal/booking"
)

func createBooking(state *reservations.State, room reservations.Room, requested int) bool {
	var name string

	fmt.Println("На чье имя оформить бронь?")

	if _, err := fmt.Scan(&name); err != nil {
		fmt.Println("Ввод завершен, бронь не создана")
		return false
	}

	entry, err := state.AddBooking(room, name, requested)

	if err != nil {
		switch {
		case errors.Is(err, reservations.ErrEmptyName):
			fmt.Println("Введите имя.")

		case errors.Is(err, reservations.ErrShortName):
			fmt.Println("Слишком короткое имя. Введите минимум два символа.")

		case errors.Is(err, reservations.ErrNotEnoughSeats):
			fmt.Println(err)

		default:
			fmt.Println("Не удалось создать бронь:", err)
		}

		return true
	}

	if err := saveBookings(state.Bookings, state.LastID); err != nil {
		fmt.Println(" Не удалось сохранить бронь:", err)
		return false
	}

	seats := room.AvailableSeats(state.Bookings)

	fmt.Printf("Бронь №%d на имя %s. Мест: %d. Осталось: %d.\n", entry.ID, entry.Name, entry.Seats, seats)

	return true
}
