package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"
const maxDays = 400

func afterNow(date, now time.Time) bool {
	d := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	n := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	return d.After(n)
}

func NextDate(now time.Time, dstart, repeat string) (string, error) {
	date, err := time.Parse(dateFormat, dstart)
	if err != nil {
		return "", err
	}

	parts := strings.Split(repeat, " ")
	if len(parts) == 0 || parts[0] == "" {
		return "", fmt.Errorf("ошибка: пустое значение")
	}

	switch parts[0] {
	case "y":
		if len(parts) != 1 {
			return "", fmt.Errorf("неверный формат: %q", repeat)
		}
		for {
			date = date.AddDate(1, 0, 0)
			if afterNow(date, now) {
				break
			}
		}
	case "d":
		if len(parts) != 2 {
			return "", fmt.Errorf("неверный формат: %q", repeat)
		}
		days, err := strconv.Atoi(parts[1])
		if err != nil || days < 1 || days > maxDays {
			return "", fmt.Errorf("ошибка интервала: %q", repeat)
		}
		for {
			date = date.AddDate(0, 0, days)
			if afterNow(date, now) {
				break
			}
		}
	default:
		return "", fmt.Errorf("неподдерживаемый формат: %q", repeat)
	}

	return date.Format(dateFormat), nil
}

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	var (
		now time.Time
		err error
	)

	if param := r.FormValue("now"); param != "" {
		now, err = time.Parse(dateFormat, param)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	} else {
		now = time.Now()
	}

	next, err := NextDate(now, r.FormValue("date"), r.FormValue("repeat"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	fmt.Fprint(w, next)
}
