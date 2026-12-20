package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestVersion(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"version"}, &out); err != nil {
		t.Fatal(err)
	}
	fields := strings.Fields(out.String())
	if len(fields) != 2 || fields[0] != "dietopro-mcp" {
		t.Fatalf("unexpected version output %q", out.String())
	}
}

func TestInvalidCommand(t *testing.T) {
	for _, args := range [][]string{{"unknown"}, {"version", "extra"}} {
		var out bytes.Buffer
		err := run(args, &out)
		if err == nil || !strings.Contains(err.Error(), "usage") || out.Len() != 0 {
			t.Errorf("%v returned %v, stdout %q", args, err, out.String())
		}
	}
}
