package testutil

import (
	"bytes"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ppicom/dietopro-mcp/internal/dietopro"
	"github.com/ppicom/dietopro-mcp/internal/plan"
)

var fixtures = flag.Bool("fixtures", false, "generate fictional data after checking the private recording")
var record = flag.Bool("record", false, "save the current plan in the private recording directory")
var replay = flag.Bool("replay", false, "check the private recording offline")

func TestPrivatePlan(t *testing.T) {
	if !*record && !*replay && !*fixtures {
		t.Skip("run make record or make test-local")
	}
	if (*record || *fixtures) && *replay {
		t.Fatal("choose either recording or replay")
	}
	local := Recording{Dir: filepath.Join("..", "..", ".recordings")}
	if *record {
		store, err := dietopro.NewTokenStore()
		if err != nil {
			t.Fatal(err)
		}
		data, err := dietopro.NewClient(store, "dev").Plan(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if err := local.save(data); err != nil {
			t.Fatal(err)
		}
	}
	data, err := local.Plan(t.Context())
	if errors.Is(err, os.ErrNotExist) {
		t.Fatal("no local plan found. Run make record first")
	}
	if err != nil {
		t.Fatal(err)
	}
	if _, err := plan.Parse(data); err != nil {
		t.Fatal(err)
	}
	if *fixtures || *record {
		if err := generateFixture(data, fixturePath); err != nil {
			t.Fatal(err)
		}
	}
}

func syntheticPlan() []byte {
	return []byte(`{"dietas":[` + strings.Repeat(`{"id":1},`, 6) + `{"id":7}]}`)
}

func TestRecording(t *testing.T) {
	local := Recording{Dir: filepath.Join(t.TempDir(), "private")}
	if _, err := local.Plan(t.Context()); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("missing recording should fail locally")
	}
	want := syntheticPlan()
	if err := local.save(want); err != nil {
		t.Fatal(err)
	}
	for path, mode := range map[string]os.FileMode{local.Dir: 0700, filepath.Join(local.Dir, "plan.json"): 0600} {
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != mode {
			t.Fatalf("expected %s to have mode %o", path, mode)
		}
	}
	for _, invalid := range []string{`{"private":`, `{"dietas":[]}`, `{"dietas":[null,null,null,null,null,null,null]}`} {
		if err := local.save([]byte(invalid)); err == nil || strings.Contains(err.Error(), "private") {
			t.Fatal("bad responses should fail without exposing their contents")
		}
	}
	got, err := local.Plan(t.Context())
	if err != nil || !bytes.Equal(got, want) {
		t.Fatal("replay must preserve the last valid response")
	}
}

func TestReplayRejectsCorruptRecording(t *testing.T) {
	local := Recording{Dir: t.TempDir()}
	if err := os.WriteFile(filepath.Join(local.Dir, "plan.json"), []byte("private"), 0600); err != nil {
		t.Fatal(err)
	}
	if data, err := local.Plan(t.Context()); err == nil || data != nil || strings.Contains(err.Error(), "private") {
		t.Fatal("corrupt recording should fail without exposing contents")
	}
}

func TestRecordingRejectsDirectorySymlink(t *testing.T) {
	local := Recording{Dir: filepath.Join(t.TempDir(), "link")}
	if err := os.Symlink(t.TempDir(), local.Dir); err != nil {
		t.Fatal(err)
	}
	if err := local.save(syntheticPlan()); err == nil {
		t.Fatal("recording followed a directory symlink")
	}
}
