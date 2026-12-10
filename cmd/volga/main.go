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

	booking := state.Bookings

	maxID := state.LastID
	for _, entry := range booking {
		if entry.ID > maxID {
			maxID = entry.ID
		}
	}

	changed := false
	for i := range booking {
		if booking[i].RoomName == "" {
			booking[i].RoomName = "Волга"
			changed = true
		}

		if booking[i].ID == 0 {
			maxID++
			booking[i].ID = maxID
			changed = true
		}
	}

	if changed {
		if err := saveBookings(booking, maxID); err != nil {
			fmt.Println("Не удалось сохранить номера броней:", err)
			return
		}
	}

	room, ok := chooseRoom(rooms, booking)
	if !ok {
		fmt.Println("Ввод завершён.")
		return
	}

	fmt.Println("Переговорная:", room.Name)
	seats := room.AvailableSeats(booking)

	for {
		var input string
		fmt.Printf("Свободных мест: %d из %d\n", seats, room.Capacity)
		fmt.Println("Сколько мест забронировать? Введи -3 для брони комнаты для группы, -2 для смены комнаты, -1 для отмены брони или 0 для перехода к сводке.")

		if _, err := fmt.Scan(&input); err != nil {
			fmt.Println("Воод запрещен")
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
			if len(booking) == 0 {
				fmt.Println("Пока нечего отменять")
				continue
			}

			printBookingList(booking)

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

			updated, canceled, found := reservations.RemoveByID(booking, number)
			if !found {
				fmt.Println("Бронь с таким номером не найдена")
				continue
			}
			booking = updated

			seats = room.AvailableSeats(booking)

			if err := saveBookings(booking, maxID); err != nil {
				fmt.Println("Не удалось сохранить отмену:", err)
				return
			}
			fmt.Printf("Отменили бронь №%d на имя %s. Освободилось мест: %d.\n", canceled.ID, canceled.Name, canceled.Seats)
		} else if requested == -2 {
			selected, ok := chooseRoom(rooms, booking)
			if !ok {
				fmt.Println("Ввод завершён.")
				return
			}

			room = selected
			seats = room.AvailableSeats(booking)
			fmt.Println("Переговорная", room.Name)
		} else if requested == -3 {
			fmt.Println("Сколько человек в группе?")

			var inputSize string
			if _, err := fmt.Scan(&inputSize); err != nil {
				fmt.Println("Ввод завершен")
				return
			}

			groupSize, err := strconv.Atoi(inputSize)
			if err != nil || groupSize <= 0 {
				fmt.Println("Введите целое число больше нуля")
				continue
			}
			suitable := reservations.RoomsForGroup(rooms, booking, groupSize)
			if len(suitable) == 0 {
				fmt.Println("Сейчас ни в одной комнате нет столько свободных мест")
				continue
			}

			fmt.Println("Подходящие комнаты:")
			for _, room := range suitable {
				fmt.Printf("%s - свободно %d из %d\n", room.Name, room.AvailableSeats(booking), room.Capacity)
			}
		} else if requested < 0 {
			fmt.Println("Введи число мест от 1, -1 для отмены или 0 для перехода к сводке.")
		} else if enoughSeats(seats, requested) {
			var name string
			fmt.Println("На чье имя оформить бронь?")
			if _, err := fmt.Scan(&name); err != nil {
				fmt.Println("Воод завершен, бронь не создана")
				return
			}
			seats = remainingSeats(seats, requested)

			maxID++
			entry := Booking{ID: maxID, Name: name, Seats: requested, RoomName: room.Name}
			booking = append(booking, entry)

			if err := saveBookings(booking, maxID); err != nil {
				fmt.Println("Не удалось сохранить бронь:", err)
				return
			}

			fmt.Printf("Бронь №%d на имя %s. Мест: %d. Осталось: %d.\n",
				entry.ID, entry.Name, entry.Seats, seats)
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

	roomBookings := room.Bookings(booking)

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
