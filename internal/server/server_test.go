package server

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"reflect"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ppicom/dietopro-mcp/internal/plan"
)

func fixedCache() *Cache {
	c := NewCache(fixture, time.Hour)
	c.now = func() time.Time { return time.Date(2025, 1, 6, 12, 0, 0, 0, time.UTC) }
	return c
}

func TestReplayProcess(t *testing.T) {
	if os.Getenv("DIETOPRO_TEST_PROCESS") != "1" {
		t.Skip("stdio child only")
	}
	if err := New(fixedCache(), "test").Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		os.Exit(1)
	}
	os.Exit(0)
}

func connect(t *testing.T, transport mcp.Transport) *mcp.ClientSession {
	t.Helper()
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	session, err := client.Connect(t.Context(), transport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

func call(t *testing.T, session *mcp.ClientSession, name string, args any) []byte {
	t.Helper()
	result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil || result.IsError || result.StructuredContent == nil || len(result.Content) == 0 {
		t.Fatalf("%s failed or missing output", name)
	}
	data, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatal("invalid structured content")
	}
	text, ok := result.Content[0].(*mcp.TextContent)
	var fromText, fromData any
	if !ok || json.Unmarshal([]byte(text.Text), &fromText) != nil || json.Unmarshal(data, &fromData) != nil || !reflect.DeepEqual(fromText, fromData) {
		t.Fatalf("%s returned different structured and text output", name)
	}
	return data
}

func TestStdio(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run=^TestReplayProcess$")
	cmd.Env = append(os.Environ(), "DIETOPRO_TEST_PROCESS=1")
	session := connect(t, &mcp.CommandTransport{Command: cmd})
	verifyWeek(t, session)
	var result response[plan.Overview]
	if json.Unmarshal(call(t, session, "get_week_overview", map[string]any{}), &result) != nil || len(result.Data.Days) != 7 || result.Data.Days[0].Meals[0].Dishes[0].ID != 41 {
		t.Fatal("unexpected overview")
	}
}
