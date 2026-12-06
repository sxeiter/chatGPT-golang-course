package main

import "fmt"

func printReport(bookings []Booking, seats int, seatsByName map[string]int) {
	total := 0
	for _, entry := range bookings {
		total += entry.Seats
		fmt.Printf("Бронь №%d - %s, мест: %d\n", entry.ID, entry.Name, entry.Seats)
	}
	fmt.Println("Всего забронировано мест", total)
	fmt.Println("Осталось свободных мест:", seats)
	fmt.Println("Успешных бронирований:", len(bookings))

	fmt.Println("История бронирований:", bookings)

	fmt.Println("Места по именам:")
	for name, count := range seatsByName {
		fmt.Printf("%s — мест: %d\n", name, count)
	}
	fmt.Println("Разных имен:", len(seatsByName))
	if seats == 0 {
		fmt.Println("Все места забронированы")
	}
}
