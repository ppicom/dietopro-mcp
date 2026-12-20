package server

import (
	"encoding/json"
	"flag"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ppicom/dietopro-mcp/internal/plan"
)

var live = flag.Bool("live", false, "check the compiled server against the current account")

func TestLive(t *testing.T) {
	if !*live {
		t.Skip("run make test-live")
	}
	path, err := filepath.Abs("../../bin/dietopro-mcp")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(path)
	cmd.Dir = t.TempDir()
	cmd.Env = append(os.Environ(), "DIETOPRO_CACHE_TTL=30m")
	verifyWeek(t, connect(t, &mcp.CommandTransport{Command: cmd}))
}

func readData[T any](t *testing.T, s *mcp.ClientSession, name string, input args) T {
	t.Helper()
	var output response[T]
	if json.Unmarshal(call(t, s, name, input), &output) != nil || output.FetchedAt.IsZero() || output.Stale {
		t.Fatalf("%s returned invalid or stale data", name)
	}
	return output.Data
}

func verifyWeek(t *testing.T, s *mcp.ClientSession) {
	overview := readData[plan.Overview](t, s, "get_week_overview", args{})
	if len(overview.Days) != 7 {
		t.Fatal("expected seven days")
	}
	meals := 0
	for i, d := range overview.Days {
		if d.Day != i+1 || len(d.Meals) == 0 {
			t.Fatal("invalid day")
		}
		meals += len(d.Meals)
	}
	shopping := readData[plan.List](t, s, "get_shopping_list", args{})
	items := 0
	for _, g := range shopping.Groups {
		items += len(g.Items)
	}
	if items == 0 {
		t.Fatal("expected shopping items")
	}
	food := shopping.Groups[0].Items[0]
	found := readData[plan.Matches](t, s, "find_food", args{"field": "ingredient", "query": food.Food})
	if len(found.Matches) == 0 || len(found.Groups) == 0 {
		t.Fatal("missing ingredient occurrences")
	}
	matched := false
	for _, group := range found.Groups {
		for _, item := range group.Items {
			if reflect.DeepEqual(item, food) {
				matched = true
			}
		}
	}
	if !matched {
		t.Fatal("shopping and search totals differ")
	}
	first := found.Matches[0]
	day := strconv.Itoa(first.Occurrence.Day)
	detail := readData[plan.DayDetail](t, s, "get_day", args{"day": day})
	dish := readData[plan.Recipe](t, s, "get_dish", args{"dish_id": first.ID})
	if dish.Dish.ID != first.ID || len(dish.Occurrences) == 0 || len(dish.Dish.Ingredients) == 0 {
		t.Fatal("invalid recipe")
	}
	present := false
	for _, m := range detail.Meals {
		for _, d := range m.Dishes {
			if d.ID == first.ID && d.Name == dish.Dish.Name {
				present = true
			}
		}
	}
	if !present {
		t.Fatal("day and recipe disagree")
	}
	nutrition := readData[plan.NutritionResult](t, s, "get_nutrition", args{"days": []string{day}})
	if len(nutrition.Rows) != 1 || !reflect.DeepEqual(nutrition.Total, detail.Total) {
		t.Fatal("nutrition and day totals differ")
	}
	for k, total := range detail.Total.Values {
		var sum float64
		for _, meal := range detail.Meals {
			sum += meal.Total.Values[k]
		}
		if math.Abs(sum-total) > 0.00001 {
			t.Fatal("meal and daily totals differ")
		}
	}
	t.Logf("days=%d meals=%d categories=%d items=%d", len(overview.Days), meals, len(shopping.Groups), items)
}
