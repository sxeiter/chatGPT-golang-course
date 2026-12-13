package main

import (
	"fmt"
	"strconv"

	reservations "example.com/volga-booking/internal/booking"
)

func cancelBooking(state *reservations.State) bool {
	if len(state.Bookings) == 0 {
		fmt.Println("Пока нечего отменять")
		return true
	}

	printBookingList(state.Bookings)

	fmt.Println("Введи номер брони для отмены или 0 для возврата")

	var input string

	if _, err := fmt.Scan(&input); err != nil {
		fmt.Println("Ввод завершен")
		return false
	}

	number, err := strconv.Atoi(input)

	if err != nil || number < 0 {
		fmt.Println("Введи номер брони из списка")
		return true
	}

	if number == 0 {
		return true
	}

	updated, canceled, found := reservations.RemoveByID(state.Bookings, number)

	if !found {
		fmt.Println("Бронь с таким номером не найдена")
		return true
	}

	state.Bookings = updated

	if err := saveBookings(state.Bookings, state.LastID); err != nil {
		fmt.Println("Не удалось сохранить отмену:", err)
		return false
	}

	fmt.Printf(
		"Отменили бронь №%d на имя %s. Комната: %s. Освободилось мест: %d.\n",
		canceled.ID,
		canceled.Name,
		canceled.RoomName,
		canceled.Seats,
	)

	return true
}
