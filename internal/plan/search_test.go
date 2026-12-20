package plan

import (
	"reflect"
	"testing"
)

func TestFoodSearch(t *testing.T) {
	w := week(t)
	w.Days[0][0].Dishes[0].Allergens = []string{"Sésamo"}
	w.Days[1][0].Dishes[0].Allergens = nil
	for _, tc := range []struct {
		q     Search
		count int
	}{
		{Search{Query: "oregano", Field: "ingredient"}, 7},
		{Search{Query: "Cuenco", Field: "dish"}, 7},
		{Search{Query: "legumbres", Field: "group"}, 7},
		{Search{Query: "legumbres", Field: "category"}, 7},
		{Search{Query: "sesamo", Field: "allergen"}, 1},
		{Search{Require: []string{"lentejas", "oregano"}}, 3},
		{Search{Without: []string{"garbanzo"}}, 3},
		{Search{Query: "mango"}, 0},
	} {
		got, err := w.Find(tc.q, monday)
		if err != nil || len(got.Matches) != tc.count {
			t.Errorf("%+v got %d: %v", tc.q, len(got.Matches), err)
		}
		if tc.q.Field == "allergen" && got.Unknown != 1 {
			t.Error("missing allergen data treated as absent")
		}
	}
	f := Selection{Days: []string{"today", "wednesday"}}
	list, err := w.Shopping(f, nil, monday)
	if err != nil {
		t.Fatal(err)
	}
	found, err := w.Find(Search{Selection: f, Query: "garbanzo"}, monday)
	if err != nil || !reflect.DeepEqual(found.Groups, list.Groups) || !reflect.DeepEqual(found.ToTaste, list.ToTaste) {
		t.Fatal("dish and ingredient hits must not double count")
	}
}
