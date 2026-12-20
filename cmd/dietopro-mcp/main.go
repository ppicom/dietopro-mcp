package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ppicom/dietopro-mcp/internal/dietopro"
	"github.com/ppicom/dietopro-mcp/internal/server"
	"io"
	"os"
	"time"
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
		ttl := 30 * time.Minute
		if value := os.Getenv("DIETOPRO_CACHE_TTL"); value != "" {
			duration, err := time.ParseDuration(value)
			if err != nil || duration < 0 {
				return errors.New("set DIETOPRO_CACHE_TTL to a duration such as 30m")
			}
			ttl = duration
		}
		store, err := dietopro.NewTokenStore()
		if err != nil {
			return err
		}
		cache := server.NewCache(dietopro.NewClient(store, version), ttl)
		return server.New(cache, version).Run(context.Background(), &mcp.StdioTransport{})
	case len(args) == 1 && args[0] == "version":
		_, err := fmt.Fprintln(out, "dietopro-mcp", version)
		return err
	case len(args) == 1 && (args[0] == "login" || args[0] == "status"):
		return authenticate(context.Background(), args[0], out)
	default:
		return errors.New("usage: dietopro-mcp login|status|version")
	}
}
