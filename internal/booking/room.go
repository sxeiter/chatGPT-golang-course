package booking

type Room struct {
	Name     string
	Capacity int
}

func (r Room) AvailableSeats(bookings []Booking) int {
	free := r.Capacity

	for _, entry := range bookings {
		if entry.RoomName == r.Name {
			free -= entry.Seats
		}
	}
	return free
}

func (r Room) Bookings(bookings []Booking) []Booking {
	var result []Booking

	for _, entry := range bookings {
		if entry.RoomName == r.Name {
			result = append(result, entry)
		}
	}
	return result
}

func RoomsForGroup(rooms []Room, bookings []Booking, groupSize int) []Room {
	var suitable []Room
	if groupSize <= 0 {
		return suitable
	}

	for _, room := range rooms {
		free := room.AvailableSeats(bookings)
		if free >= groupSize {
			suitable = append(suitable, room)
		}
	}
	return suitable
}
