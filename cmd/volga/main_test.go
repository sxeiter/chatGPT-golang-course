package main

import "testing"

func TestSeatsForName(t *testing.T) {
	bookings := []Booking{
		{Name: "Павел", Seats: 1},
		{Name: "Анна", Seats: 2},
		{Name: "Павел", Seats: 3},
	}

	cases := []struct {
		name string
		want int
	}{
		{name: "Павел", want: 4},
		{name: "Анна", want: 2},
		{name: "Олег", want: 0},
	}
	for _, c := range cases {
		got := seatsForName(bookings, c.name)
		if got != c.want {
			t.Errorf("Имя %s: получили %d мест, ожидали %d", c.name, got, c.want)
		}
	}

	t.Logf("Брони в тесте: %+v", bookings)
	got := seatsForName(bookings, "Павел")
	want := 4
	if got != want {
		t.Errorf("Для Павла получили %d мест, ожидали %d", got, want)
	}

	got = seatsForName(bookings, "Олег")
	want = 0
	if got != want {
		t.Errorf("Для Олега получили %d мест, ожидали %d", got, want)
	}

	got = seatsForName(bookings, "Анна")
	want = 2
	if got != want {
		t.Errorf("Для Анны получили %d мест, ожидали %d", got, want)
	}
}

func TestEnoughSeats(t *testing.T) {
	cases := []struct {
		seats     int
		requested int
		want      bool
	}{
		{seats: 3, requested: 3, want: true},
		{seats: 2, requested: 3, want: false},
		{seats: 5, requested: 2, want: true},
		{seats: 1, requested: 1, want: true},
	}

	for _, c := range cases {
		got := enoughSeats(c.seats, c.requested)
		if got != c.want {
			t.Errorf("Свободно %d, запрошено %d: получили %t, ожидали %t", c.seats, c.requested, got, c.want)
		}
	}
}

func TestRemainingSeats(t *testing.T) {
	cases := []struct {
		seats     int
		requested int
		want      int
	}{
		{seats: 3, requested: 2, want: 1},
		{seats: 3, requested: 3, want: 0},
	}

	for _, c := range cases {
		got := remainingSeats(c.seats, c.requested)
		if got != c.want {
			t.Errorf("Свободно %d, запросили %d: осталось %d, ожидали %d",
				c.seats, c.requested, got, c.want)
		}
	}
}

func TestNameKey(t *testing.T) {
	got := nameKey("aNnA")
	want := "anna"

	if got != want {
		t.Errorf("Ожидали %s, получили %s", want, got)
	}

	got = nameKey("ПАВЕЛ")
	want = "павел"
	if got != want {
		t.Errorf("Ожидали %s, получили %s", want, got)
	}
}
