package plan

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
)

type Ingredient struct {
	Food     string   `json:"food"`
	Group    string   `json:"group,omitempty"`
	Category string   `json:"category,omitempty"`
	Grams    *float64 `json:"grams,omitempty"`
	Measure  string   `json:"household_measure,omitempty"`
}
type Supplement struct {
	Name   string   `json:"name"`
	Amount *float64 `json:"amount,omitempty"`
}
type DishRef struct {
	ID   int    `json:"dish_id"`
	Name string `json:"name"`
}
type Dish struct {
	DishRef
	Allergens   []string           `json:"allergens"`
	Ingredients []Ingredient       `json:"ingredients"`
	Nutrients   map[string]float64 `json:"nutrients"`
	Notes       string             `json:"notes,omitempty"`
	Duration    *float64           `json:"duration,omitempty"`
	Servings    *float64           `json:"servings,omitempty"`
	Image       string             `json:"image_url,omitempty"`
}
type MealInfo struct {
	Type string `json:"meal_type"`
	Name string `json:"meal_name"`
	Time string `json:"time"`
}
type Meal struct {
	MealInfo
	Dishes      []Dish
	Supplements []Supplement
}
type Metadata struct {
	ID      int    `json:"plan_id"`
	Created string `json:"created,omitempty"`
	Updated string `json:"updated,omitempty"`
}
type Week struct {
	Metadata
	Days [7][]Meal
}
type object = map[string]any

func field[T any](o object, k string) T { v, _ := o[k].(T); return v }
func number(o object, k string) *float64 {
	if n, ok := o[k].(float64); ok {
		return &n
	}
	return nil
}
func objects(o object, k string) []object {
	var out []object
	for _, v := range field[[]any](o, k) {
		if m, ok := v.(object); ok {
			out = append(out, m)
		}
	}
	return out
}

var macros = map[string]string{"energia": "kcal", "proteinas_totales": "protein_g", "glucidos_totales": "carbs_g", "grasas_totales": "fat_g", "fibra": "fiber_g"}

func parseDish(p object, hideGrams, hideMeasures bool) Dish {
	recipe := field[object](p, "super_plato")
	d := Dish{DishRef: DishRef{int(field[float64](p, "id")), field[string](recipe, "nombre")}, Notes: field[string](recipe, "observaciones"), Duration: number(recipe, "duracion"), Servings: number(recipe, "comensales"), Nutrients: map[string]float64{}}
	if image := field[string](recipe, "thumbnail"); image != "" {
		d.Image = "https://dietopro.com/uploads/platos/" + url.PathEscape(image)
	}
	if list := field[[]any](p, "alergenos"); list != nil {
		d.Allergens = []string{}
		for _, a := range list {
			if s, ok := a.(string); ok {
				d.Allergens = append(d.Allergens, s)
			}
		}
	}
	for k, v := range p {
		n, ok := v.(float64)
		if !ok || k == "id" || k == "vet100" || k == "vet_racion" || k == "talla_plato" {
			continue
		}
		if name := macros[k]; name != "" {
			k = name
		}
		d.Nutrients[k] = n
	}
	for _, raw := range objects(p, "alimento_cantidades") {
		food := field[object](raw, "alimento")
		i := Ingredient{Food: field[string](food, "nombre"), Group: field[string](field[object](food, "grupo_alimento"), "nombre"), Category: strings.TrimSpace(field[string](field[object](food, "super_grupo_alimento"), "nombre"))}
		if !hideGrams {
			i.Grams = number(raw, "cantidad")
		}
		if !hideMeasures {
			i.Measure = field[string](raw, "medida_casera")
		}
		d.Ingredients = append(d.Ingredients, i)
	}
	return d
}

func Parse(data []byte) (*Week, error) {
	var raw object
	if json.Unmarshal(data, &raw) != nil || len(objects(raw, "dietas")) != 7 {
		return nil, errors.New("expected a seven-day Dietopro plan")
	}
	patient := field[object](raw, "paciente")
	hide := field[bool](patient, "hide_quantities")
	labels := map[string]string{}
	for _, l := range objects(field[object](patient, "owner"), "nombre_ingestas") {
		labels[field[string](l, "ingesta_type")] = field[string](l, "ingesta_name")
	}
	w := &Week{Metadata: Metadata{int(field[float64](raw, "id")), field[string](raw, "created"), field[string](raw, "updated")}}
	for index, day := range objects(raw, "dietas") {
		for key, v := range day {
			m, ok := v.(object)
			if !ok || key == "id" || key == "nombre_horario" {
				continue
			}
			meal := Meal{MealInfo: MealInfo{key, cmp.Or(labels[key], key), field[string](m, "hora")}}
			for _, item := range objects(m, "subingestas") {
				if p := field[object](item, "plato"); p != nil {
					meal.Dishes = append(meal.Dishes, parseDish(p, hide, field[bool](patient, "hide_medidas_caseras")))
				}
				if s := field[object](item, "suplemento_cantidad"); s != nil {
					dose := Supplement{Name: field[string](field[object](s, "suplemento"), "nombre")}
					if !hide {
						dose.Amount = number(s, "cantidad")
					}
					meal.Supplements = append(meal.Supplements, dose)
				}
			}
			w.Days[index] = append(w.Days[index], meal)
		}
		if len(w.Days[index]) == 0 {
			return nil, fmt.Errorf("no meals on day %d", index+1)
		}
		slices.SortFunc(w.Days[index], func(a, b Meal) int { return cmp.Or(strings.Compare(a.Time, b.Time), strings.Compare(a.Type, b.Type)) })
	}
	return w, nil
}
