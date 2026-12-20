package plan

import (
	"errors"
	"slices"
	"strings"
	"time"
)

type Search struct {
	Selection
	Query   string   `json:"query,omitempty" jsonschema:"Spanish substring, case and accent insensitive."`
	Field   string   `json:"field,omitempty" jsonschema:"any (default), ingredient, dish, group, category or allergen."`
	Require []string `json:"require_ingredients,omitempty" jsonschema:"Require every ingredient substring in the same dish."`
	Without []string `json:"exclude_foods,omitempty" jsonschema:"Skip dishes containing any matching ingredient, group or category."`
}
type Match struct {
	Occurrence Occurrence `json:"location"`
	DishRef
	Ingredients []Ingredient `json:"ingredients,omitempty"`
	Allergens   []string     `json:"allergens"`
}
type Matches struct {
	Matches []Match    `json:"matches"`
	Groups  []Category `json:"totals"`
	ToTaste []Total    `json:"to_taste,omitempty"`
	Unknown int        `json:"unknown_allergen_occurrences,omitempty"`
}

func contains(text, term string) bool { return strings.Contains(fold(text), fold(term)) }

func (q Search) accepts(d Dish) bool {
	for _, term := range q.Require {
		if !slices.ContainsFunc(d.Ingredients, func(i Ingredient) bool { return contains(i.Food, term) }) {
			return false
		}
	}
	for _, term := range q.Without {
		for _, i := range d.Ingredients {
			if contains(i.Food, term) || contains(i.Group, term) || contains(i.Category, term) {
				return false
			}
		}
	}
	return true
}

func (q Search) matches(field, value string) bool {
	return (q.Field == "any" || q.Field == field) && contains(value, q.Query)
}

func (w *Week) Find(q Search, now time.Time) (Matches, error) {
	var out Matches
	if q.Field == "" {
		q.Field = "any"
	}
	if !slices.Contains([]string{"any", "ingredient", "dish", "group", "category", "allergen"}, q.Field) {
		return out, errors.New("field must be any, ingredient, dish, group, category or allergen")
	}
	q.Query = strings.TrimSpace(q.Query)
	if q.Query == "" && (q.Field != "any" || len(q.Require)+len(q.Without) == 0) {
		return out, errors.New("provide a query or an ingredient filter")
	}
	for _, term := range slices.Concat(q.Require, q.Without) {
		if fold(term) == "" {
			return out, errors.New("food filters must not be blank")
		}
	}
	meals, err := w.selectMeals(q.Selection, now)
	if err != nil {
		return out, err
	}
	out.Matches = []Match{}
	totals := basket{}
	for _, m := range meals {
		for _, d := range m.meal.Dishes {
			if !q.accepts(d) {
				continue
			}
			if d.Allergens == nil {
				out.Unknown++
			}
			whole := q.matches("dish", d.Name) || slices.ContainsFunc(d.Allergens, func(a string) bool { return q.matches("allergen", a) })
			match := Match{Occurrence: m.Occurrence, DishRef: d.DishRef, Allergens: d.Allergens}
			for _, i := range d.Ingredients {
				if whole || q.matches("ingredient", i.Food) || q.matches("group", i.Group) || q.matches("category", i.Category) {
					match.Ingredients = append(match.Ingredients, i)
					totals.add(i)
				}
			}
			if whole || len(match.Ingredients) > 0 {
				out.Matches = append(out.Matches, match)
			}
		}
	}
	list := totals.list(1)
	out.Groups, out.ToTaste = list.Groups, list.ToTaste
	return out, nil
}
