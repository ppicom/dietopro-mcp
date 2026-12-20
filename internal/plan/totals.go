package plan

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

var defaults = []string{"kcal", "protein_g", "carbs_g", "fat_g", "fiber_g"}

type Totals struct {
	Values  map[string]float64 `json:"values"`
	Missing []string           `json:"incomplete,omitempty"`
}

func sum(dishes []Dish, keys []string) Totals {
	result := Totals{Values: map[string]float64{}}
	for _, k := range keys {
		complete := len(dishes) > 0
		var total float64
		for _, d := range dishes {
			v, ok := d.Nutrients[k]
			if !ok {
				complete = false
				break
			}
			total += v
		}
		if complete {
			result.Values[k] = total
		} else {
			result.Missing = append(result.Missing, k)
		}
	}
	return result
}

type Nutrition struct {
	Selection
	Nutrients []string `json:"nutrients,omitempty" jsonschema:"Default kcal, protein_g, carbs_g, fat_g, fiber_g. Use Spanish API keys such as hierro for micronutrients without assumed units."`
	Group     string   `json:"group_by,omitempty" jsonschema:"day (default), meal or dish occurrence."`
	Operation string   `json:"operation,omitempty" jsonschema:"sum (default), average, min_max, ranking, contribution or macro_distribution."`
	By        string   `json:"rank_by,omitempty" jsonschema:"Nutrient to rank by. Defaults to the first requested nutrient."`
	Limit     int      `json:"limit,omitempty" jsonschema:"Maximum ranked rows. Zero returns all."`
}

type Row struct {
	Day  int    `json:"day"`
	Meal string `json:"meal_type,omitempty"`
	ID   int    `json:"dish_id,omitempty"`
	Name string `json:"dish,omitempty"`
	Totals
	Percent     map[string]float64 `json:"percent,omitempty"`
	MacroEnergy *float64           `json:"estimated_macro_kcal,omitempty"`
}

type bucket struct {
	row    Row
	dishes []Dish
}

func (w *Week) buckets(q Nutrition, now time.Time) ([]bucket, error) {
	meals, err := w.selectMeals(q.Selection, now)
	if err != nil {
		return nil, err
	}
	var groups []bucket
	for _, m := range meals {
		dishes := m.meal.Dishes
		switch q.Group {
		case "day":
			if len(groups) == 0 || groups[len(groups)-1].row.Day != m.Day {
				groups = append(groups, bucket{row: Row{Day: m.Day}})
			}
			last := &groups[len(groups)-1]
			last.dishes = append(last.dishes, dishes...)
		case "meal":
			groups = append(groups, bucket{Row{Day: m.Day, Meal: m.Type}, dishes})
		case "dish":
			for _, d := range dishes {
				groups = append(groups, bucket{Row{Day: m.Day, Meal: m.Type, ID: d.ID, Name: d.Name}, []Dish{d}})
			}
		default:
			return nil, errors.New("group_by must be day, meal or dish")
		}
	}
	return groups, nil
}

func (w *Week) nutrientKeys(keys []string) ([]string, error) {
	if len(keys) == 0 {
		return defaults, nil
	}
	known := map[string]bool{}
	for _, k := range defaults {
		known[k] = true
	}
	for _, day := range w.Days {
		for _, meal := range day {
			for _, d := range meal.Dishes {
				for k := range d.Nutrients {
					known[k] = true
				}
			}
		}
	}
	var result []string
	for _, key := range keys {
		if alias := macros[key]; alias != "" {
			key = alias
		}
		if !known[key] {
			return nil, fmt.Errorf("unknown nutrient %q, use a macro or a key returned by get_dish", key)
		}
		if !slices.Contains(result, key) {
			result = append(result, key)
		}
	}
	return result, nil
}

func (w *Week) Summarize(q Nutrition, now time.Time) ([]Row, Totals, error) {
	if q.Group == "" {
		q.Group = "day"
	}
	keys, err := w.nutrientKeys(q.Nutrients)
	if err != nil {
		return nil, Totals{}, err
	}
	groups, err := w.buckets(q, now)
	if err != nil {
		return nil, Totals{}, err
	}
	rows := []Row{}
	var all []Dish
	for _, g := range groups {
		g.row.Totals = sum(g.dishes, keys)
		rows = append(rows, g.row)
		all = append(all, g.dishes...)
	}
	return rows, sum(all, keys), nil
}
