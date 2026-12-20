package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
)

const version = "dev"

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	switch {
	case len(args) == 0:
		return errors.New("the MCP server is not available in this build")
	case len(args) == 1 && args[0] == "version":
		_, err := fmt.Fprintln(out, "dietopro-mcp", version)
		return err
	case len(args) == 1 && (args[0] == "login" || args[0] == "status"):
		return authenticate(context.Background(), args[0], out)
	default:
		return errors.New("usage: dietopro-mcp login|status|version")
	}
}
