package main

import (
	"fmt"
	"os"
	"strconv"

	reservations "example.com/volga-booking/internal/booking"
	"example.com/volga-booking/internal/storage"
)

const bookingsFile = "bookings.json"

type Booking = reservations.Booking

func main() {
	room := "Волга"
	fmt.Println("Переговорная:", room)
	seats := 3
	var booking []Booking

	var state reservations.State
	readErr := storage.LoadJSON(bookingsFile, &state)

	if readErr == nil {
		booking = state.Bookings
	} else if !os.IsNotExist(readErr) {
		readErr = storage.LoadJSON(bookingsFile, &booking)
	}

	if readErr == nil {
		fmt.Println("Загружено броней:", len(booking))
	} else if os.IsNotExist(readErr) {
		fmt.Println("Истории пока нет. Начинаем с пустого списка.")
	} else {
		fmt.Println("Не удалось загрузить историю:", readErr)
		return
	}

	maxID := state.LastID
	for _, entry := range booking {
		if entry.ID > maxID {
			maxID = entry.ID
		}
	}

	changed := false
	for i := range booking {
		if booking[i].ID == 0 {
			maxID++
			booking[i].ID = maxID
			changed = true
		}
	}

	if changed {
		if err := saveBookings(booking); err != nil {
			fmt.Println("Не удалось сохранить номера броней:", err)
			return
		}
	}

	seatsByName := make(map[string]int)
	for _, entry := range booking {
		seats -= entry.Seats
		seatsByName[entry.NameKey()] += entry.Seats
	}
	for {
		var input string
		fmt.Println("Свободных мест:", seats)
		fmt.Println("Сколько мест забронировать? Введи -1 для выбора брони по номеру или 0 для перехода к сводке.")
		fmt.Scan(&input)
		requested, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println("Введите число цифрами, например 1 или 2")
			continue
		}

		if requested == 0 {
			fmt.Println("Бронирование завершено")
			break
		} else if requested == -1 {
			if len(booking) == 0 {
				fmt.Println("Пока нечего отменять")
				continue
			}
			fmt.Println("Список броней:")
			for _, entry := range booking {
				fmt.Printf("№%d — %s, мест: %d\n", entry.ID, entry.Name, entry.Seats)
			}
			fmt.Println("Введи номер брони для отмены или 0, чтобы вернуться в меню.")
			var numberText string
			if _, err := fmt.Scan(&numberText); err != nil {
				return
			}
			number, err := strconv.Atoi(numberText)
			if err != nil || number < 0 {
				fmt.Println("Введи номер брони из списка.")
				continue
			}
			if number == 0 {
				continue
			}

			index := -1
			for i, entry := range booking {
				if entry.ID == number {
					index = i
					break
				}
			}
			if index == -1 {
				fmt.Println("Бронь с таким номером не найдена.")
				continue
			}

			canceled := booking[index]
			booking = append(booking[:index], booking[index+1:]...)
			seats += canceled.Seats
			seatsByName[canceled.NameKey()] -= canceled.Seats

			if seatsByName[canceled.NameKey()] == 0 {
				delete(seatsByName, canceled.NameKey())
			}

			if err := saveBookings(booking); err != nil {
				fmt.Println("Не удалось сохранить отмену:", err)
				return
			}
			fmt.Printf("Отменили бронь на имя %s. Освободилось мест: %d.\n", canceled.Name, canceled.Seats)
		} else if requested < 0 {
			fmt.Println("Введи число мест от 1, -1 для отмены или 0 для перехода к сводке.")
		} else if enoughSeats(seats, requested) {
			seats = remainingSeats(seats, requested)
			var name string
			fmt.Println("На чье имя оформить бронь?")
			fmt.Scan(&name)
			maxID++
			entry := Booking{ID: maxID, Name: name, Seats: requested}
			booking = append(booking, entry)
			seatsByName[entry.NameKey()] += entry.Seats
			if err := saveBookings(booking); err != nil {
				fmt.Println("Не удалось сохранить бронь:", err)
				return
			}

			fmt.Printf("Бронь №%d на имя %s. Мест: %d. Осталось: %d.\n",
				entry.ID, entry.Name, entry.Seats, seats)
		} else {
			missing := requested - seats
			fmt.Printf("Недостаточно свободных мест. Запрошено: %d. Доступно: %d. Не хватает %d.\n", requested, seats, missing)
			if seats == 0 {
				fmt.Println("Все места заняты. Введи -1, для отмены брони, или 0, чтобы перейти к сводке.")
			} else if seats == 1 {
				fmt.Println("Можно забронировать только одно место.")
			} else {
				fmt.Printf("Можно забронировать от 1 до %d мест.\n", seats)
			}
		}
	}

	printReport(booking, seats, seatsByName)

	for {
		var searchName string
		fmt.Println("Чьи брони посчитать? Введи 0, чтобы выйти.")
		fmt.Scan(&searchName)
		if searchName == "0" {
			return
		}
		totalForName, found := seatsByName[nameKey(searchName)]

		if !found {
			fmt.Printf("По имени %s бронирований нет.\n", searchName)
		} else {
			fmt.Printf("%s забронировал(а) мест: %d\n", searchName, totalForName)
		}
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

func nameKey(name string) string {
	return reservations.NameKey(name)
}

func saveBookings(bookings []Booking) error {
	return storage.SaveJSON(bookingsFile, bookings)
}
