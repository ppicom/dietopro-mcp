package plan

import (
	"cmp"
	"errors"
	"math"
	"slices"
	"strings"
	"time"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

type Total struct {
	Food        string         `json:"food"`
	Grams       *float64       `json:"total_grams,omitempty"`
	Occurrences int            `json:"occurrences"`
	Measures    map[string]int `json:"household_measures,omitempty"`
}
type Category struct {
	Category string  `json:"category"`
	Items    []Total `json:"items"`
}
type List struct {
	Servings    float64      `json:"servings"`
	Groups      []Category   `json:"groups"`
	ToTaste     []Total      `json:"to_taste,omitempty"`
	Supplements []Supplement `json:"supplements,omitempty"`
}
type foodKey struct{ category, name string }
type basket map[foodKey]Total

func (b basket) add(i Ingredient) {
	key := foodKey{i.Category, i.Food}
	t := b[key]
	if t.Occurrences == 0 {
		t = Total{Food: i.Food, Grams: new(float64), Measures: map[string]int{}}
	}
	t.Occurrences++
	if i.Measure != "" {
		t.Measures[i.Measure]++
	}
	if t.Grams != nil && i.Grams != nil {
		*t.Grams += *i.Grams
	} else {
		t.Grams = nil
	}
	b[key] = t
}

func (b basket) list(scale float64) List {
	order := collate.New(language.Spanish, collate.IgnoreCase, collate.IgnoreDiacritics)
	compare := func(a, b string) int { return cmp.Or(order.CompareString(a, b), strings.Compare(a, b)) }
	keys := make([]foodKey, 0, len(b))
	for k := range b {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b foodKey) int { return cmp.Or(compare(a.category, b.category), compare(a.name, b.name)) })
	result := List{Servings: scale, Groups: []Category{}}
foods:
	for _, key := range keys {
		t := b[key]
		if t.Grams != nil {
			if *t.Grams == 0 && len(t.Measures) == 1 {
				for measure, n := range t.Measures {
					if fold(measure) == "al gusto" && n == t.Occurrences {
						result.ToTaste = append(result.ToTaste, t)
						continue foods
					}
				}

			}
			grams := math.Round(*t.Grams*scale*10) / 10
			t.Grams = &grams
		}
		n := len(result.Groups)
		if n == 0 || result.Groups[n-1].Category != key.category {
			result.Groups = append(result.Groups, Category{Category: key.category})
			n++
		}
		group := &result.Groups[n-1]
		group.Items = append(group.Items, t)
	}
	return result
}

func (w *Week) Shopping(f Selection, servings *float64, now time.Time) (List, error) {
	scale := 1.0
	if servings != nil {
		scale = *servings
	}
	if scale <= 0 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		return List{}, errors.New("servings must be positive")
	}
	meals, err := w.selectMeals(f, now)
	if err != nil {
		return List{}, err
	}
	b := basket{}
	amounts := map[string]*float64{}
	for _, m := range meals {
		for _, d := range m.meal.Dishes {
			for _, food := range d.Ingredients {
				b.add(food)
			}
		}
		for _, s := range m.meal.Supplements {
			amount, seen := amounts[s.Name]
			if !seen {
				amount = new(float64)
			}
			if amount != nil && s.Amount != nil {
				*amount += *s.Amount * scale
			} else {
				amount = nil
			}
			amounts[s.Name] = amount
		}
	}
	result := b.list(scale)
	for name, amount := range amounts {
		result.Supplements = append(result.Supplements, Supplement{name, amount})
	}
	slices.SortFunc(result.Supplements, func(a, b Supplement) int { return strings.Compare(a.Name, b.Name) })
	return result, nil
}
