package booking

import (
	"fmt"
	"strings"
)

type Booking struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Seats    int    `json:"seats"`
	RoomName string `json:"room_name"`
}

type State struct {
	LastID   int       `json:"last_id"`
	Bookings []Booking `json:"bookings"`
}

func (s *State) NextID() int {
	s.LastID++
	return s.LastID
}

func (s *State) AddBooking(room Room, name string, seats int) (Booking, error) {
	if seats <= 0 {
		return Booking{}, ErrInvalidSeats
	}

	name = strings.TrimSpace(name)
	if name == "" {
		return Booking{}, ErrEmptyName
	}

	length := len([]rune(name))
	if length < 2 {
		return Booking{}, ErrShortName
	}

	available := room.AvailableSeats(s.Bookings)
	if seats > available {
		return Booking{}, fmt.Errorf("%w: запрошено %d, доступно %d", ErrNotEnoughSeats, seats, available)
	}

	entry := Booking{
		ID:       s.NextID(),
		Name:     name,
		Seats:    seats,
		RoomName: room.Name,
	}

	s.Bookings = append(s.Bookings, entry)
	return entry, nil
}

func NameKey(name string) string {
	return strings.ToLower(name)
}

func (b Booking) NameKey() string {
	return NameKey(b.Name)
}

func IndexByID(bookings []Booking, id int) int {
	for i, entry := range bookings {
		if entry.ID == id {
			return i
		}
	}
	return -1
}

func RemoveByID(bookings []Booking, id int) ([]Booking, Booking, bool) {
	index := IndexByID(bookings, id)
	if index == -1 {
		return bookings, Booking{}, false
	}

	canceled := bookings[index]
	bookings = append(bookings[:index], bookings[index+1:]...)
	return bookings, canceled, true
}
