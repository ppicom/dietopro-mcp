package plan

import (
	"cmp"
	"errors"
	"slices"
	"time"
)

type NutritionResult struct {
	Operation string             `json:"operation"`
	Group     string             `json:"group_by"`
	Count     int                `json:"group_count"`
	Rows      []Row              `json:"rows"`
	Total     Totals             `json:"total"`
	Average   map[string]float64 `json:"average,omitempty"`
	Minimum   map[string]float64 `json:"minimum,omitempty"`
	Maximum   map[string]float64 `json:"maximum,omitempty"`
	Basis     string             `json:"basis"`
}

func distribution(row *Row) {
	if len(row.Missing) > 0 {
		return
	}
	energy := map[string]float64{"protein_g": 4 * row.Values["protein_g"], "carbs_g": 4 * row.Values["carbs_g"], "fat_g": 9 * row.Values["fat_g"]}
	kcal := energy["protein_g"] + energy["carbs_g"] + energy["fat_g"]
	row.MacroEnergy = &kcal
	if kcal > 0 {
		row.Percent = map[string]float64{"protein": energy["protein_g"] * 100 / kcal, "carbs": energy["carbs_g"] * 100 / kcal, "fat": energy["fat_g"] * 100 / kcal}
	}
}

func (w *Week) Analyze(q Nutrition, now time.Time) (NutritionResult, error) {
	q.Operation = cmp.Or(q.Operation, "sum")
	q.Group = cmp.Or(q.Group, "day")
	result := NutritionResult{Group: q.Group, Operation: q.Operation, Basis: "Prescribed dishes only. Supplements excluded. Missing values are not zero."}
	if q.Operation == "macro_distribution" {
		q.Nutrients = []string{"protein_g", "carbs_g", "fat_g"}
	}
	if q.Operation == "ranking" && q.By != "" {
		q.Nutrients = append([]string{q.By}, q.Nutrients...)
	}
	keys, err := w.nutrientKeys(q.Nutrients)
	if err != nil {
		return result, err
	}
	rows, total, err := w.Summarize(q, now)
	if err != nil {
		return result, err
	}
	result.Count = len(rows)
	result.Rows, result.Total = rows, total
	if q.Limit < 0 || (q.Operation != "ranking" && (q.Limit != 0 || q.By != "")) {
		return result, errors.New("use rank_by and a nonnegative limit only with ranking")
	}
	switch q.Operation {
	case "sum":
	case "average", "min_max":
		result.Average = map[string]float64{}
		result.Minimum = map[string]float64{}
		result.Maximum = map[string]float64{}
		for key := range total.Values {
			var values []float64
			for _, row := range rows {
				if v, ok := row.Values[key]; ok {
					values = append(values, v)
				}
			}
			if len(values) != len(rows) || len(values) == 0 {
				continue
			}
			if q.Operation == "average" {
				result.Average[key] = total.Values[key] / float64(len(values))
			} else {
				result.Minimum[key] = slices.Min(values)
				result.Maximum[key] = slices.Max(values)
			}
		}
	case "ranking":
		key := keys[0]
		result.Basis += " Descending by " + key + " with unknowns last."
		slices.SortStableFunc(rows, func(a, b Row) int {
			x, okX := a.Values[key]
			y, okY := b.Values[key]
			if okX && !okY {
				return -1
			}
			if okY && !okX {
				return 1
			}
			return cmp.Compare(y, x)
		})
		if q.Limit > 0 && q.Limit < len(rows) {
			result.Rows = rows[:q.Limit]
		}
	case "contribution":
		result.Basis += " Percent of the selected total for each nutrient."
		for i, row := range rows {
			rows[i].Percent = map[string]float64{}
			for k, v := range row.Values {
				if total.Values[k] > 0 {
					rows[i].Percent[k] = v * 100 / total.Values[k]
				}
			}
		}
	case "macro_distribution":
		result.Basis += " Estimated percentages of macro energy using 4 kcal/g for protein and carbohydrates and 9 kcal/g for fat."
		for i := range rows {
			distribution(&rows[i])
		}
	default:
		return result, errors.New("operation must be sum, average, min_max, ranking, contribution or macro_distribution")
	}
	return result, nil
}
