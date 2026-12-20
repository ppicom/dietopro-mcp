package plan

import "testing"

func TestSummaries(t *testing.T) {
	w := week(t)
	q := Nutrition{Nutrients: []string{"protein_g", "hierro", "proteinas_totales"}}
	rows, total, err := w.Summarize(q, monday)
	if err != nil || len(rows) != 7 || total.Values["protein_g"] != 88 || len(total.Values) != 2 {
		t.Fatal("expected 88 g over seven days with measured zero iron")
	}
	delete(w.Days[0][0].Dishes[0].Nutrients, "hierro")
	q.Group = "meal"
	rows, total, err = w.Summarize(q, monday)
	if err != nil || len(rows) != 8 || len(rows[1].Missing) != 2 || len(total.Missing) != 1 || total.Missing[0] != "hierro" {
		t.Fatal("expected missing iron and unknown supplement nutrients")
	}
	if _, ok := total.Values["hierro"]; ok {
		t.Fatal("reported incomplete iron as zero")
	}
	q.Group = "dish"
	rows, _, err = w.Summarize(q, monday)
	if err != nil || len(rows) != 7 || rows[0].ID != 41 {
		t.Fatal("unexpected prescribed dishes")
	}
	q.Nutrients = []string{"id"}
	if _, _, err := w.Summarize(q, monday); err == nil {
		t.Fatal("treated metadata as nutrition")
	}
}
