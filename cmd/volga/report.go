package main

import (
	"fmt"

	reservations "example.com/volga-booking/internal/booking"
)

func printReport(bookings []Booking, seats int, seatsByName map[string]int) {
	printBookingList(bookings)
	total := 0
	for _, entry := range bookings {
		total += entry.Seats
	}
	fmt.Println("Всего забронировано мест", total)
	fmt.Println("Осталось свободных мест:", seats)
	fmt.Println("Успешных бронирований:", len(bookings))

	fmt.Println("Места по именам:")
	for name, count := range seatsByName {
		fmt.Printf("%s — мест: %d\n", name, count)
	}
	fmt.Println("Разных имен:", len(seatsByName))
	if seats == 0 {
		fmt.Println("Все места забронированы")
	}
}

func printBookingList(bookings []reservations.Booking) {
	if len(bookings) == 0 {
		fmt.Println("Броней пока нет")
		return
	}
	fmt.Println("Список броней:")
	for _, entry := range bookings {
		fmt.Printf("№%d — %s, комната: %s, мест: %d\n",
			entry.ID, entry.Name, entry.RoomName, entry.Seats)
	}
}
