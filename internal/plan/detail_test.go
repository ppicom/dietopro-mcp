package plan

import "testing"

func TestDinnerRecipe(t *testing.T) {
	w := week(t)
	day, err := w.Day("tomorrow", "CENA", monday)
	if err != nil || day.Day != 2 || len(day.Meals) != 1 || day.Total.Values["protein_g"] != 12 {
		t.Fatal("expected Tuesday dinner")
	}
	plate := day.Meals[0].Dishes[0]
	recipe, err := w.Recipe(plate.ID)
	if err != nil || recipe.Dish.Name != plate.Name || len(recipe.Occurrences) != 3 || recipe.Dish.Notes != "Mezclar y servir." || *recipe.Dish.Servings != 1 || *recipe.Dish.Duration != 10 {
		t.Fatal("recipe did not match dinner")
	}
	if _, ok := recipe.Dish.Nutrients["hierro"]; !ok {
		t.Fatal("missing micronutrient")
	}
	if _, ok := plate.Nutrients.Values["hierro"]; ok {
		t.Fatal("unexpected micronutrient in summary")
	}
	for _, id := range []int{0, 9999} {
		if _, err := w.Recipe(id); err == nil {
			t.Error("accepted invalid dish")
		}
	}
	if _, err := w.Day("2", "recena1", monday); err == nil {
		t.Error("accepted missing meal")
	}
}
