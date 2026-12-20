package plan

import "testing"

func TestShopping(t *testing.T) {
	w := week(t)
	f := Selection{Days: []string{"1", "2", "3", "4", "5"}, Meals: []string{"Cena"}, Exclude: []Exclusion{{"3", "cena"}}}
	scale := 1.5
	list, err := w.Shopping(f, &scale, monday)
	if err != nil || len(list.Groups) != 1 || len(list.ToTaste) != 1 || len(list.Supplements) != 0 {
		t.Fatal("unexpected shopping sections")
	}
	if len(list.Groups[0].Items) != 2 || list.Groups[0].Items[0].Food != "Garbanzos" {
		t.Fatal("expected alphabetical legume totals")
	}
	for _, food := range list.Groups[0].Items {
		if *food.Grams != 450 || food.Occurrences != 2 || food.Measures["1 taza"] != 2 {
			t.Fatal("incorrect scaling or counts")
		}
	}
	scale = 0
	if _, err := w.Shopping(f, &scale, monday); err == nil {
		t.Fatal("accepted zero servings")
	}
	w.Days[0][0].Dishes[0].Ingredients[0].Grams = nil
	list, err = w.Shopping(Selection{}, nil, monday)
	if err != nil || list.Groups[0].Items[0].Grams != nil || len(list.Supplements) != 1 {
		t.Fatal("missing quantity treated as zero or supplement lost")
	}
}
