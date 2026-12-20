package plan

import "testing"

func TestAnalysis(t *testing.T) {
	w := week(t)
	run := func(op string) NutritionResult {
		q := Nutrition{Operation: op, Nutrients: []string{"protein_g", "hierro"}}
		if op == "ranking" {
			q.Limit = 2
		}
		result, err := w.Analyze(q, monday)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	if run("average").Average["protein_g"] != 88.0/7 {
		t.Error("wrong average")
	}
	r := run("min_max")
	if r.Minimum["protein_g"] != 12 || r.Maximum["protein_g"] != 13 {
		t.Error("wrong range")
	}
	r = run("ranking")
	if len(r.Rows) != 2 || r.Rows[0].Day != 1 || r.Rows[1].Day != 3 {
		t.Error("unstable ranking")
	}
	r = run("contribution")
	if len(r.Rows[0].Percent) != 1 || r.Rows[0].Percent["protein_g"] != 1300.0/88 {
		t.Error("invalid contribution")
	}
	r = run("macro_distribution")
	if *r.Rows[0].MacroEnergy != 217 || r.Rows[0].Percent["protein"] != 5200.0/217 {
		t.Error("wrong macro proportions")
	}
	delete(w.Days[0][0].Dishes[0].Nutrients, "protein_g")
	if run("macro_distribution").Rows[0].Percent != nil {
		t.Error("calculated incomplete distribution")
	}
}
