package main

import (
	"fmt"
	"strconv"

	reservations "example.com/volga-booking/internal/booking"
)

func printRoomMenu(rooms []reservations.Room, bookings []reservations.Booking) {
	fmt.Println("Выбери переговорную:")

	for i, room := range rooms {
		free := room.AvailableSeats(bookings)

		if free == 0 {
			fmt.Printf("%d — %s: мест нет\n", i+1, room.Name)
		} else {
			fmt.Printf("%d — %s: свободно %d из %d\n",
				i+1, room.Name, free, room.Capacity)
		}
	}
}

func roomIndex(choise string, roomCount int) (int, bool) {
	number, err := strconv.Atoi(choise)
	if err != nil || number < 1 || number > roomCount {
		return 0, false
	}
	return number - 1, true
}

func chooseRoom(rooms []reservations.Room, bookings []reservations.Booking) (reservations.Room, bool) {
	for {
		printRoomMenu(rooms, bookings)

		var choise string
		if _, err := fmt.Scan(&choise); err != nil {
			return reservations.Room{}, false
		}

		index, ok := roomIndex(choise, len(rooms))
		if !ok {
			fmt.Printf("Введи номер комнаты от 1 до %d.\n", len(rooms))
			continue
		}
		return rooms[index], true
	}
}
