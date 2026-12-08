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

	printRoomMenu(rooms)

	var choise string
	if _, err := fmt.Scan(&choise); err != nil {
		return
	}

	number, err := strconv.Atoi(choise)
	if err != nil || number < 1 || number > len(rooms) {
		fmt.Println("Такого номера комнаты нет")
		return
	}

	room := rooms[number-1]
	fmt.Println("Переговорная:", room.Name)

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

	fmt.Println("Свободные места по комнатам:")
	for _, currentRoom := range rooms {
		free := currentRoom.AvailableSeats(booking)
		fmt.Printf("%s: %d из %d\n", currentRoom.Name, free, currentRoom.Capacity)
	}

	seats := room.AvailableSeats(booking)

	for {
		var input string
		fmt.Printf("Свободных мест: %d из %d\n", seats, room.Capacity)
		fmt.Println("Сколько мест забронировать? Введи -2 для смены комнаты, -1 для отмены брони или 0 для перехода к сводке.")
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
			printRoomMenu(rooms)

			var choice string
			if _, err := fmt.Scan(&choice); err != nil {
				return
			}

			number, err := strconv.Atoi(choice)
			if err != nil || number < 1 || number > len(rooms) {
				fmt.Println("Такого номера комнаты нет.")
				continue
			}

			room = rooms[number-1]
			seats = room.AvailableSeats(booking)
			fmt.Println("Переговорная:", room.Name)
		} else if requested < 0 {
			fmt.Println("Введи число мест от 1, -1 для отмены или 0 для перехода к сводке.")
		} else if enoughSeats(seats, requested) {
			seats = remainingSeats(seats, requested)
			var name string
			fmt.Println("На чье имя оформить бронь?")
			fmt.Scan(&name)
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
		fmt.Scan(&searchName)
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
