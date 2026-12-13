package booking

import "errors"

var (
	ErrInvalidSeats   = errors.New("некорректное количество мест")
	ErrEmptyName      = errors.New("имя не может быть пустым")
	ErrShortName      = errors.New("имя должно содержать минимум два символа")
	ErrNotEnoughSeats = errors.New("недостаточно свободных мест")
)
