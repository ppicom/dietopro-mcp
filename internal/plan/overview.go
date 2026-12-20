package plan

import "fmt"

type Overview struct {
	Metadata
	Days []DaySummary `json:"days"`
}
type DaySummary struct {
	Day   int           `json:"day"`
	Label string        `json:"label"`
	Meals []MealSummary `json:"meals"`
}
type MealSummary struct {
	MealInfo
	Dishes      []DishRef `json:"dishes,omitempty"`
	Supplements []string  `json:"supplements,omitempty"`
}

func (w *Week) Overview() Overview {
	result := Overview{Metadata: w.Metadata}
	for i, meals := range w.Days {
		day := DaySummary{Day: i + 1, Label: fmt.Sprintf("Día %d", i+1)}
		for _, m := range meals {
			summary := MealSummary{MealInfo: m.MealInfo}
			for _, d := range m.Dishes {
				summary.Dishes = append(summary.Dishes, d.DishRef)
			}
			for _, s := range m.Supplements {
				summary.Supplements = append(summary.Supplements, s.Name)
			}
			day.Meals = append(day.Meals, summary)
		}
		result.Days = append(result.Days, day)
	}
	return result
}
