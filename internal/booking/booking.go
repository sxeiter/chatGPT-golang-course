package booking

import "strings"

type Booking struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Seats int    `json:"seats"`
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
