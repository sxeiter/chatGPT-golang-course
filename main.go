package main

import (
	"fmt"
	"strconv"
	"strings"
)

type Booking struct {
	Name  string
	Seats int
}

func main() {
	room := "Волга"
	fmt.Println("Переговорная:", room)
	seats := 3
	var booking []Booking
	seatsByName := make(map[string]int)
	for seats > 0 {
		var input string
		fmt.Println("Свободных мест:", seats)
		fmt.Println("Сколько мест хочешь забронировать? Введи 0, чтобы выйти.")
		fmt.Scan(&input)
		requested, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println("Введите число цифрами, например 1 или 2")
			continue
		}

		if requested == 0 {
			fmt.Println("Бронирование завершено")
			break
		} else if requested < 0 {
			fmt.Println("Нужно запросить хотя бы одно место")
		} else if enoughSeats(seats, requested) {
			seats = remainingSeats(seats, requested)
			var name string
			fmt.Println("На чье имя оформить бронь?")
			fmt.Scan(&name)
			entry := Booking{Name: name, Seats: requested}
			booking = append(booking, entry)
			seatsByName[strings.ToLower(name)] += requested
			fmt.Printf("Забронировано мест: %d. Осталось: %d.\n", requested, seats)
		} else {
			fmt.Printf("Недостаточно свободных мест. Запрошено: %d. Доступно: %d.\n", requested, seats)
		}
	}

	total := 0
	for i, entry := range booking {
		total = total + entry.Seats
		fmt.Printf("Бронь №%d - %s, мест: %d\n", i+1, entry.Name, entry.Seats)
	}
	fmt.Println("Всего забронировано мест", total)

	fmt.Println("Успешных бронирований:", len(booking))
	fmt.Println("История бронирований:", booking)
	fmt.Println("Места по именам:")
	for name, count := range seatsByName {
		fmt.Printf("%s — мест: %d\n", name, count)
	}
	fmt.Println("Разных имен:", len(seatsByName))
	if seats == 0 {
		fmt.Println("Все места забронированы")
	}

	var searchName string
	fmt.Println("Чьи брони посчитать?")
	fmt.Scan(&searchName)
	totalForName, found := seatsByName[strings.ToLower(searchName)]

	if !found {
		fmt.Printf("По имени %s бронирований нет.\n", searchName)
	} else {
		fmt.Printf("%s забронировал(а) мест: %d\n", searchName, totalForName)
	}

}

func enoughSeats(seats int, requested int) bool {
	return seats >= requested
}

func remainingSeats(seats int, requested int) int {
	return seats - requested
}

func seatsForName(bookings []Booking, name string) int {
	totalForName := 0
	for _, entry := range bookings {
		if entry.Name == name {
			totalForName += entry.Seats
		}
	}
	return totalForName
}
