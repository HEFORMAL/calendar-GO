package main

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

func TimeNow() time.Time {
	return time.Now()
}

func currentDayOfTheWeek() string { //текущий день недели
	t := TimeNow()
	switch t.Weekday() {
	case time.Monday:
		return "Понедельник"
	case time.Tuesday:
		return "Вторник"
	case time.Wednesday:
		return "Среда"
	case time.Thursday:
		return "Четверг"
	case time.Friday:
		return "Пятница"
	case time.Saturday:
		return "Суббота"
	case time.Sunday:
		return "Воскресенье"
	}
	return ""
}

func dayOrNight() string { //возвращает, День сейчас или Ночь
	t := TimeNow()
	hour := t.Hour()
	if hour >= 10 && hour <= 22 {
		return "День"
	}
	return "Ночь"
}

func nextFriday() int { //вычисляет, сколько дней до следующей пятницы, включая сегодняшний день
	t := TimeNow()
	switch t.Weekday() {
	case time.Friday:
		return 0
	case time.Saturday:
		return 6
	case time.Sunday:
		return 5
	case time.Monday:
		return 4
	case time.Tuesday:
		return 3
	case time.Wednesday:
		return 2
	case time.Thursday:
		return 1
	}
	return 0
}

func CheckCurrentDayOfTheWeek(answer string) bool { // проверяет, знает ли пользователь, какой сейчас день недели.
	answer_low := strings.ToLower(answer)
	t := strings.ToLower(currentDayOfTheWeek())
	if t == answer_low {
		return true
	} else {
		return false
	}
}

func CheckNowDayOrNight(answer string) (bool, error) { //проверяет, знает ли пользователь, день сейчас или ночь.
	if utf8.RuneCountInString(answer) != 4 {
		return false, errors.New("исправь свой ответ, а лучше ложись поспать")
	}
	Now := strings.ToLower(dayOrNight())
	userAnswer := strings.ToLower(answer)
	if Now == userAnswer {
		return true, nil
	} else {
		return false, nil
	}
}

func main() {
	fmt.Println(currentDayOfTheWeek())
	fmt.Println(dayOrNight())
	fmt.Println(nextFriday())
}

// Для проверки длины строки используйте функцию utf8.RuneCountInString().
