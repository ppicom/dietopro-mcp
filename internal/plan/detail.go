package plan

import (
	"errors"
	"fmt"
	"time"
)

type Portion struct {
	DishRef
	Allergens   []string     `json:"allergens"`
	Ingredients []Ingredient `json:"ingredients"`
	Nutrients   Totals       `json:"nutrients"`
}
type MealDetail struct {
	MealInfo
	Dishes      []Portion    `json:"dishes,omitempty"`
	Supplements []Supplement `json:"supplements,omitempty"`
	Total       Totals       `json:"total"`
}
type DayDetail struct {
	Day   int          `json:"day"`
	Label string       `json:"label"`
	Meals []MealDetail `json:"meals"`
	Total Totals       `json:"total"`
}
type Recipe struct {
	Dish        Dish         `json:"dish"`
	Occurrences []Occurrence `json:"occurrences"`
}

func (w *Week) Day(day, meal string, now time.Time) (DayDetail, error) {
	n, err := dayNumber(day, now)
	if err != nil {
		return DayDetail{}, err
	}
	selection := Selection{Days: []string{day}}
	if meal != "" {
		selection.Meals = []string{meal}
	}
	meals, err := w.selectMeals(selection, now)
	if err != nil {
		return DayDetail{}, err
	}
	result := DayDetail{Day: n, Label: fmt.Sprintf("Día %d", n)}
	var all []Dish
	for _, m := range meals {
		dishes := m.meal.Dishes
		detail := MealDetail{MealInfo: m.MealInfo, Supplements: m.meal.Supplements, Total: sum(dishes, defaults)}
		for _, d := range dishes {
			detail.Dishes = append(detail.Dishes, Portion{d.DishRef, d.Allergens, d.Ingredients, sum([]Dish{d}, defaults)})
		}
		result.Meals = append(result.Meals, detail)
		all = append(all, dishes...)
	}
	result.Total = sum(all, defaults)
	return result, nil
}

func (w *Week) Recipe(id int) (Recipe, error) {
	var recipe Recipe
	if id <= 0 {
		return recipe, errors.New("dish_id must be positive")
	}
	for i, day := range w.Days {
		for _, m := range day {
			for _, d := range m.Dishes {
				if d.ID == id {
					recipe.Dish = d
					recipe.Occurrences = append(recipe.Occurrences, Occurrence{i + 1, m.MealInfo})
				}
			}
		}
	}
	if len(recipe.Occurrences) == 0 {
		return recipe, errors.New("dish not found in the current plan. Use get_week_overview for dish IDs")
	}
	return recipe, nil
}
