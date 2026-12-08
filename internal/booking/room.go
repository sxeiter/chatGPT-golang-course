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
