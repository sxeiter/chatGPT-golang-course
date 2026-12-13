package main

import (
	"fmt"
	"os"
	"strconv"

	reservations "example.com/volga-booking/internal/booking"
)

const (
	commandReport     = 0
	commandCancel     = -1
	commandChangeRoom = -2
	commandSearch     = -3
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

bookingLoop:
	for {
		var input string

		fmt.Printf("Свободных мест: %d из %d\n", seats, room.Capacity)

		fmt.Println("Сколько мест забронировать?")
		fmt.Printf("%d — поиск комнаты для группы\n", commandSearch)
		fmt.Printf("%d — сменить переговорную\n", commandChangeRoom)
		fmt.Printf("%d — отменить бронь\n", commandCancel)
		fmt.Printf("%d — перейти к сводке\n", commandReport)

		if _, err := fmt.Scan(&input); err != nil {
			fmt.Println("Ввод завершён.")
			return
		}

		requested, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println("Введите целое число.")
			continue
		}

		switch {
		case requested == commandReport:
			fmt.Println("Бронирование завершено.")
			break bookingLoop

		case requested == commandCancel:
			if !cancelBooking(&state) {
				return
			}

		case requested == commandChangeRoom:
			selected, ok := chooseRoom(rooms, state.Bookings)
			if !ok {
				fmt.Println("Ввод завершён.")
				return
			}

			room = selected
			fmt.Println("Переговорная:", room.Name)

		case requested == commandSearch:
			if !searchRoomsForGroup(rooms, state.Bookings) {
				return
			}

		case requested < 0:
			fmt.Println("Неизвестная команда.")

		case enoughSeats(seats, requested):
			if !createBooking(&state, room, requested) {
				return
			}

		default:
			missing := requested - seats

			fmt.Printf(
				"Недостаточно свободных мест. Запрошено: %d. Доступно: %d. Не хватает: %d.\n",
				requested, seats, missing,
			)

			switch seats {
			case 0:
				fmt.Println("Все места заняты.")

			case 1:
				fmt.Println("Можно забронировать только одно место.")

			default:
				fmt.Printf("Можно забронировать от 1 до %d мест.\n", seats)
			}
		}

		seats = room.AvailableSeats(state.Bookings)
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
