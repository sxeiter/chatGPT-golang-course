package booking

import "strings"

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
