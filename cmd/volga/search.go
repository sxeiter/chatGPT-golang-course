package main

import (
	"fmt"
	"strconv"

	reservations "example.com/volga-booking/internal/booking"
)

func searchRoomsForGroup(rooms []reservations.Room, bookings []Booking) bool {
	fmt.Println("Сколько человек в группе?")
	var inputSize string

	if _, err := fmt.Scan(&inputSize); err != nil {
		fmt.Println("Ввод завершен")
		return false
	}

	groupSize, err := strconv.Atoi(inputSize)
	if err != nil || groupSize <= 0 {
		fmt.Println("Введите целое число больше нуля")
		return true
	}

	suitable := reservations.RoomsForGroup(rooms, bookings, groupSize)
	if len(suitable) == 0 {
		fmt.Println("Подходящих переговорных нет")
		return true
	}

	fmt.Println("Подходящие комнаты:")

	for _, candidate := range suitable {
		fmt.Printf("%s свободно %d из %d\n", candidate.Name, candidate.AvailableSeats(bookings), candidate.Capacity)
	}
	return true
}
