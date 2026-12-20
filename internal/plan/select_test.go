package plan

import (
	"testing"
	"time"
)

var monday = time.Date(2025, 1, 5, 23, 0, 0, 0, time.UTC)

func TestDays(t *testing.T) {
	for s, want := range map[string]int{"hoy": 1, "tomorrow": 2, "ayer": 7, "MIÉRCOLES": 3, "sAbAdO": 6, "Friday": 5, "Día 4": 4, "7": 7} {
		if got, err := dayNumber(s, monday); err != nil || got != want {
			t.Errorf("%s resolved to %d", s, got)
		}
	}
	if day, _ := dayNumber("tomorrow", monday.Add(-time.Second)); day != 1 {
		t.Error("wrong rollover at Madrid midnight")
	}
	if _, err := dayNumber("9", monday); err == nil {
		t.Error("accepted invalid day")
	}
}
func TestSelection(t *testing.T) {
	w := week(t)
	f := Selection{Days: []string{"this_weekend", "domingo"}, Meals: []string{"CÉNA"}, Exclude: []Exclusion{{"6", "cena"}}}
	got, err := w.selectMeals(f, monday)
	if err != nil || len(got) != 1 || got[0].Day != 7 {
		t.Fatal("expected Sunday dinner only")
	}
	w.Days[0][0].Name = "Colación"
	w.Days[0][1].Name = "Colación"
	if _, err := w.resolve("colacion"); err == nil {
		t.Fatal("expected ambiguous meal")
	}
}
