package main

import (
	"fmt"
	"strconv"
	"time"
)

const (
	dateTimeLayout = "02.01.2006 15:04"
	minDuration    = 15
	maxDuration    = 480
)

func main() {
	var dateInput string
	var timeInput string

	fmt.Println("Введите дату встречи в формате ДД.ММ.ГГГГ")

	if _, err := fmt.Scan(&dateInput); err != nil {
		fmt.Println("Ошибка ввода")
		return
	}

	fmt.Println("Введите время встречи в формате ЧЧ:ММ")

	if _, err := fmt.Scan(&timeInput); err != nil {
		fmt.Println("Ошибка ввода")
		return
	}

	dateTimeInput := dateInput + " " + timeInput

	meeting, err := time.ParseInLocation(
		dateTimeLayout,
		dateTimeInput,
		time.Local,
	)

	if err != nil {
		fmt.Println("Некорректная дата или время:", err)
		return
	}

	var durationInput string
	fmt.Println("Введите продолжительность встречи в минутах")
	if _, err := fmt.Scan(&durationInput); err != nil {
		fmt.Println("Ошибка ввода")
		return
	}

	minutes, err := strconv.Atoi(durationInput)

	if err != nil {
		fmt.Println("Введите целое число")
		return
	}

	if minutes < minDuration || minutes > maxDuration {
		fmt.Printf(
			"Продолжительность встречи должна быть от %d до %d минут\n",
			minDuration, maxDuration,
		)
		return
	}

	duration := time.Duration(minutes) * time.Minute

	end := meeting.Add(duration)

	fmt.Println("Встреча запланирована")
	fmt.Println("Начало:", meeting.Format(dateTimeLayout))
	fmt.Println("Окончание:", end.Format(dateTimeLayout))
	fmt.Printf("Продолжительность: %d минут\n", minutes)
	fmt.Println("День недели:", meeting.Weekday())
}
