package server

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var update = flag.Bool("update-golden", false, "replace expected responses using the fictional week")

type args = map[string]any

func memorySession(t *testing.T) *mcp.ClientSession {
	a, b := mcp.NewInMemoryTransports()
	server, err := New(fixedCache(), "test").Connect(t.Context(), a, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Close() })
	return connect(t, b)
}

func TestGolden(t *testing.T) {
	session := memorySession(t)
	cases := map[string]args{
		"get_week_overview": {"refresh": true},
		"get_day":           {"day": "tomorrow", "meal": "Cena"},
		"get_dish":          {"dish_id": 40},
		"get_shopping_list": {"days": []string{"1", "2", "3"}, "exclude": []args{{"day": "2", "meal": "cena"}}, "servings": 1.5},
		"find_food":         {"query": "oregano", "days": []string{"hoy"}},
		"get_nutrition":     {"operation": "average", "nutrients": []string{"protein_g"}, "days": []string{"lunes", "martes"}},
	}
	list, err := session.ListTools(t.Context(), nil)
	if err != nil || len(list.Tools) != len(cases) {
		t.Fatal("expected exactly six tools")
	}
	for _, tool := range list.Tools {
		input, ok := cases[tool.Name]
		if !ok {
			t.Fatal("unexpected tool")
		}
		schema, err := json.Marshal(tool.InputSchema)
		if err != nil || !bytes.Contains(schema, []byte(`"refresh"`)) || tool.OutputSchema == nil || tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Fatalf("missing schema or read-only annotation for %s", tool.Name)
		}
		for field := range input {
			if !bytes.Contains(schema, []byte(`"`+field+`"`)) {
				t.Fatalf("missing %s.%s", tool.Name, field)
			}
		}
		data := call(t, session, tool.Name, input)
		var buf bytes.Buffer
		if err := json.Indent(&buf, data, "", "  "); err != nil {
			t.Fatal(err)
		}
		buf.WriteByte('\n')
		file := filepath.Join("../../testdata/golden", tool.Name+".json")
		if *update {
			if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, buf.Bytes(), 0644); err != nil {
				t.Fatal(err)
			}
		}
		expected, err := os.ReadFile(file)
		if err != nil || !bytes.Equal(expected, buf.Bytes()) {
			t.Errorf("%s changed, review before running make update-golden", tool.Name)
		}
	}
}

func TestInvalidInputs(t *testing.T) {
	session := memorySession(t)
	for name, input := range map[string]args{
		"get_day": {"day": "9"}, "get_dish": {"dish_id": -1}, "get_shopping_list": {"servings": 0}, "find_food": {"query": " "}, "get_nutrition": {"operation": "invalid"},
	} {
		r, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: input})
		if err != nil || !r.IsError || len(r.Content) == 0 {
			t.Errorf("%s did not provide a tool error", name)
		}
	}
}
