package plan

import (
	"bytes"
	"os"
	"testing"
)

func fixture(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile("../../testdata/fixtures/plan.json")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func week(t *testing.T) *Week {
	t.Helper()
	w, err := Parse(fixture(t))
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func TestParse(t *testing.T) {
	w := week(t)
	if len(w.Days[0]) != 2 || w.Days[0][0].Name != "Cena" || w.Days[0][1].Supplements[0].Name != "Ejemplo" {
		t.Fatal("unexpected meal order or labels")
	}
	d := w.Days[0][0].Dishes[0]
	if d.ID != 41 || d.Nutrients["protein_g"] != 13 || *d.Ingredients[0].Grams != 150 || d.Ingredients[0].Category != "Legumbres" {
		t.Fatal("unexpected dish")
	}
	data := bytes.ReplaceAll(fixture(t), []byte(":false"), []byte(":true"))
	hidden, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	food := hidden.Days[0][0].Dishes[0].Ingredients[0]
	if food.Grams != nil || food.Measure != "" || hidden.Days[0][1].Supplements[0].Amount != nil {
		t.Fatal("hidden quantities leaked")
	}
}
