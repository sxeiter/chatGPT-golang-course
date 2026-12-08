package main

import (
	"fmt"

	reservations "example.com/volga-booking/internal/booking"
)

func printRoomMenu(rooms []reservations.Room) {
	fmt.Println("Выбери переговорную:")
	for i, room := range rooms {
		fmt.Printf("%d - %s\n", i+1, room.Name)
	}
}
