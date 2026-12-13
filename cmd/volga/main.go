package main

import (
	"fmt"
	"os"
	"strconv"

	reservations "example.com/volga-booking/internal/booking"
)

const bookingsFile = "bookings.json"

type Booking = reservations.Booking

func main() {
	rooms := []reservations.Room{
		{Name: "Волга", Capacity: 3},
		{Name: "Кама", Capacity: 5},
	}

	state, readErr := loadState(bookingsFile)
	if readErr == nil {
		fmt.Println("Загружено броней:", len(state.Bookings))
	} else if os.IsNotExist(readErr) {
		fmt.Println("Истории пока нет. Начинаем с пустого списка.")
	} else {
		fmt.Println("Не удалось загрузить историю:", readErr)
		return
	}

	for _, entry := range state.Bookings {
		if entry.ID > state.LastID {
			state.LastID = entry.ID
		}
	}
	changed := false
	for i := range state.Bookings {
		if state.Bookings[i].RoomName == "" {
			state.Bookings[i].RoomName = "Волга"
			changed = true
		}

		if state.Bookings[i].ID == 0 {
			state.Bookings[i].ID = state.NextID()
			changed = true
		}
	}

	if changed {
		if err := saveBookings(state.Bookings, state.LastID); err != nil {
			fmt.Println("Не удалось сохранить номера броней:", err)
			return
		}
	}

	room, ok := chooseRoom(rooms, state.Bookings)
	if !ok {
		fmt.Println("Ввод завершён.")
		return
	}

	fmt.Println("Переговорная:", room.Name)
	seats := room.AvailableSeats(state.Bookings)

	for {
		var input string
		fmt.Printf("Свободных мест: %d из %d\n", seats, room.Capacity)
		fmt.Println("Сколько мест забронировать? Введи -3 для поиска комнаты для группы, -2 для смены комнаты, -1 для отмены брони или 0 для перехода к сводке.")

		if _, err := fmt.Scan(&input); err != nil {
			fmt.Println("Ввод запрещен")
			return
		}

		requested, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println("Введите число цифрами, например 1 или 2")
			continue
		}

		if requested == 0 {
			fmt.Println("Бронирование завершено")
			break
		} else if requested == -1 {
			if len(state.Bookings) == 0 {
				fmt.Println("Пока нечего отменять")
				continue
			}

			printBookingList(state.Bookings)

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

			updated, canceled, found := reservations.RemoveByID(state.Bookings, number)
			if !found {
				fmt.Println("Бронь с таким номером не найдена")
				continue
			}
			state.Bookings = updated

			seats = room.AvailableSeats(state.Bookings)

			if err := saveBookings(state.Bookings, state.LastID); err != nil {
				fmt.Println("Не удалось сохранить отмену:", err)
				return
			}
			fmt.Printf("Отменили бронь №%d на имя %s. Освободилось мест: %d.\n", canceled.ID, canceled.Name, canceled.Seats)
		} else if requested == -2 {
			selected, ok := chooseRoom(rooms, state.Bookings)
			if !ok {
				fmt.Println("Ввод завершён")
				return
			}

			room = selected
			seats = room.AvailableSeats(state.Bookings)
			fmt.Println("Переговорная", room.Name)
		} else if requested == -3 {
			if !searchRoomsForGroup(rooms, state.Bookings) {
				return
			}
		} else if requested < 0 {
			fmt.Println("Введи число мест от 1, -1 для отмены или 0 для перехода к сводке.")
		} else if enoughSeats(seats, requested) {
			var name string

			fmt.Println("На чье имя оформить бронь?")

			if _, err := fmt.Scan(&name); err != nil {
				fmt.Println("Ввод завершен, бронь не создана")
				return
			}

			entry, created := state.AddBooking(room, name, requested)
			if !created {
				fmt.Println("Не удалось создать бронь")
				continue
			}

			if err := saveBookings(state.Bookings, state.LastID); err != nil {
				fmt.Println("Не удалось сохранить бронь:", err)
				return
			}

			seats = room.AvailableSeats(state.Bookings)
			fmt.Printf("Бронь №%d на имя %s. Мест: %d. Осталось: %d.\n", entry.ID, entry.Name, entry.Seats, seats)
		} else {
			missing := requested - seats
			fmt.Printf("Недостаточно свободных мест. Запрошено: %d. Доступно: %d. Не хватает %d.\n", requested, seats, missing)
			switch seats {
			case 0:
				fmt.Println("Все места заняты. Введи -1, для отмены брони, или 0, чтобы перейти к сводке.")
			case 1:
				fmt.Println("Можно забронировать только одно место.")
			default:
				fmt.Printf("Можно забронировать от 1 до %d мест.\n", seats)
			}
		}
	}

	roomBookings := room.Bookings(state.Bookings)

	roomSeatsByName := make(map[string]int)
	for _, entry := range roomBookings {
		roomSeatsByName[entry.NameKey()] += entry.Seats
	}

	fmt.Println("Сводка по комнате:", room.Name)
	printReport(roomBookings, seats, roomSeatsByName)

	for {
		var searchName string
		fmt.Printf("Чьи брони посчитать в комнате «%s»? Введи 0, чтобы выйти.\n", room.Name)

		if _, err := fmt.Scan(&searchName); err != nil {
			fmt.Println("Поиск завершен")
			return
		}

		if searchName == "0" {
			return
		}
		totalForName, found := roomSeatsByName[nameKey(searchName)]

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
