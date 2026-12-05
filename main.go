package main

import (
	"fmt"
	"strconv"
)

func main() {
	room := "Волга"
	fmt.Println("Переговорная:", room)
	seats := 3
	var booking []int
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
			booking = append(booking, requested)
			fmt.Printf("Забронировано мест: %d. Осталось: %d.\n", requested, seats)
		} else {
			fmt.Printf("Недостаточно свободных мест. Запрошено: %d. Доступно: %d.\n", requested, seats)
		}
	}

	total := 0
	for _, count := range booking {
		total = total + count
	}
	fmt.Println("Всего забронировано мест", total)

	fmt.Println("Успешных бронирований:", len(booking))
	fmt.Println("История бронирований:", booking)
	if seats == 0 {
		fmt.Println("Все места забронированы")
	}
}

func enoughSeats(seats int, requested int) bool {
	return seats >= requested
}

func remainingSeats(seats int, requested int) int {
	return seats - requested
}
