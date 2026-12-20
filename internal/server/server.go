package server

import (
	"context"
	"errors"
	"os"
	"time"
	_ "time/tzdata"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ppicom/dietopro-mcp/internal/plan"
)

type Options struct {
	Refresh bool `json:"refresh,omitempty" jsonschema:"Fetch the latest plan even if cached."`
}

func (r Options) force() bool { return r.Refresh }

type response[T any] struct {
	Freshness
	Data T `json:"data"`
}

func register[I interface{ force() bool }, O any](s *mcp.Server, c *Cache, name, description string, run func(*plan.Week, I, time.Time) (O, error)) {
	tool := &mcp.Tool{Name: name, Description: description, Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}
	mcp.AddTool(s, tool, func(ctx context.Context, _ *mcp.CallToolRequest, in I) (*mcp.CallToolResult, response[O], error) {
		w, info, err := c.Get(ctx, in.force())
		if errors.Is(err, os.ErrNotExist) {
			err = errors.New("no session found. Run dietopro-mcp login")
		}
		if err != nil {
			return nil, response[O]{}, err
		}
		data, err := run(w, in, c.now())
		return nil, response[O]{info, data}, err
	})
}

func New(c *Cache, version string) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "dietopro-mcp", Version: version}, nil)
	register(s, c, "get_week_overview", "List the current repeating week from Monday (Día 1) to Sunday with meal times, dishes, IDs and supplements.", func(w *plan.Week, _ Options, _ time.Time) (plan.Overview, error) { return w.Overview(), nil })
	register(s, c, "get_shopping_list", "Group ingredients by category. Household measures map original text to occurrence counts. Supplements have no known unit.", func(w *plan.Week, in shoppingInput, now time.Time) (plan.List, error) {
		return w.Shopping(in.Selection, in.Servings, now)
	})
	register(s, c, "find_food", "Search Spanish food data. Dish or allergen matches include the entire dish. Use field ingredient for food-only totals. Missing allergen data is unknown.", func(w *plan.Week, in findInput, now time.Time) (plan.Matches, error) { return w.Find(in.Search, now) })
	register(s, c, "get_nutrition", "Analyze prescribed dishes only. Group by day, meal or dish. Missing values are unknown. Micronutrient keys have no assumed units.", func(w *plan.Week, in nutritionInput, now time.Time) (plan.NutritionResult, error) {
		return w.Analyze(in.Nutrition, now)
	})
	register(s, c, "get_day", "Return ingredients, allergens, supplements and prescribed dish macros for a day or one meal. Totals exclude supplements.", func(w *plan.Week, in dayInput, now time.Time) (plan.DayDetail, error) {
		return w.Day(in.Day, in.Meal, now)
	})
	register(s, c, "get_dish", "Look up one prescribed portion, preparation notes, available nutrients and all occurrences. Duration units are unconfirmed.", func(w *plan.Week, in dishInput, _ time.Time) (plan.Recipe, error) { return w.Recipe(in.ID) })
	return s
}

type shoppingInput struct {
	Options
	plan.Selection
	Servings *float64 `json:"servings,omitempty" jsonschema:"Positive multiplier for amounts. Occurrences and household measure counts stay unscaled."`
}

type findInput struct {
	Options
	plan.Search
}

type nutritionInput struct {
	Options
	plan.Nutrition
}

type dayInput struct {
	Options
	Day  string `json:"day" jsonschema:"One day from 1 (Monday) to 7, an English or Spanish weekday, today, tomorrow or yesterday in Madrid."`
	Meal string `json:"meal,omitempty" jsonschema:"Optional raw meal type or Spanish display name."`
}
type dishInput struct {
	Options
	ID int `json:"dish_id" jsonschema:"Prescribed dish ID from the current plan."`
}
