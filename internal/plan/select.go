package plan

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

func fold(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return unicode.ToLower(r)
	}, norm.NFD.String(strings.TrimSpace(s)))
}

var madrid = func() *time.Location {
	loc, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		panic(err)
	}
	return loc
}()

func dayNumber(s string, now time.Time) (int, error) {
	s = fold(s)
	today := (int(now.In(madrid).Weekday()) + 6) % 7
	switch s {
	case "today", "hoy":
		return today + 1, nil
	case "tomorrow", "manana":
		return (today+1)%7 + 1, nil
	case "yesterday", "ayer":
		return (today+6)%7 + 1, nil
	}
	for i, name := range strings.Fields("monday tuesday wednesday thursday friday saturday sunday lunes martes miercoles jueves viernes sabado domingo") {
		n := i%7 + 1
		if s == name || s == strconv.Itoa(n) || s == "dia "+strconv.Itoa(n) {
			return n, nil
		}
	}
	return 0, errors.New("use 1–7 (Monday–Sunday), a weekday in English or Spanish, today, tomorrow or yesterday")
}

type Exclusion struct {
	Day  string `json:"day" jsonschema:"One day or weekday."`
	Meal string `json:"meal" jsonschema:"Meal type or display name to skip."`
}
type Selection struct {
	Days    []string    `json:"days,omitempty" jsonschema:"Default all. Use 1–7 as strings, English or Spanish weekdays, today, tomorrow, yesterday or this_weekend in Madrid."`
	Meals   []string    `json:"meals,omitempty" jsonschema:"Meal types or Spanish display names to include. Default all."`
	Exclude []Exclusion `json:"exclude,omitempty" jsonschema:"Individual day and meal pairs to skip."`
}
type Occurrence struct {
	Day int `json:"day"`
	MealInfo
}
type selected struct {
	Occurrence
	meal Meal
}

func (w *Week) resolve(name string) (string, error) {
	var labels, keys []string
	query := fold(name)
	for _, day := range w.Days {
		for _, m := range day {
			if fold(m.Type) == query {
				return m.Type, nil
			}
			if fold(m.Name) == query && !slices.Contains(labels, m.Type) {
				labels = append(labels, m.Type)
			}
			if !slices.Contains(keys, m.Type) {
				keys = append(keys, m.Type)
			}
		}
	}
	if len(labels) != 1 {
		return "", fmt.Errorf("unknown or ambiguous meal, use one of %s", strings.Join(keys, ", "))
	}
	return labels[0], nil
}

func (w *Week) selectMeals(f Selection, now time.Time) ([]selected, error) {
	days := map[int]bool{}
	for _, s := range f.Days {
		if fold(s) == "this_weekend" {
			days[6], days[7] = true, true
			continue
		}
		d, err := dayNumber(s, now)
		if err != nil {
			return nil, err
		}
		days[d] = true
	}
	meals := map[string]bool{}
	for _, s := range f.Meals {
		key, err := w.resolve(s)
		if err != nil {
			return nil, err
		}
		meals[key] = true
	}
	skip := map[Exclusion]bool{}
	for _, x := range f.Exclude {
		d, err := dayNumber(x.Day, now)
		if err != nil {
			return nil, err
		}
		m, err := w.resolve(x.Meal)
		if err != nil {
			return nil, err
		}
		skip[Exclusion{strconv.Itoa(d), m}] = true
	}
	var result []selected
	for i, day := range w.Days {
		if len(days) > 0 && !days[i+1] {
			continue
		}
		for _, m := range day {
			if len(meals) > 0 && !meals[m.Type] || skip[Exclusion{strconv.Itoa(i + 1), m.Type}] {
				continue
			}
			result = append(result, selected{Occurrence{i + 1, m.MealInfo}, m})
		}
	}
	if len(result) == 0 {
		return nil, errors.New("no meals match those days and filters")
	}
	return result, nil
}
