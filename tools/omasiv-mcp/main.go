// Command omasiv-mcp is a Model Context Protocol server over stdio. It lets an assistant read
// the Reader's health and write a cleanup plan into the app's inbox. It changes nothing else:
// it never fetches, never opens git for writing and never calls the app's API.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// appName is the product name; the only place it is written.
const appName = "omasiv"

func main() {
	dataDir := flag.String("data-dir", "", "the app's data directory (default: the app's own)")
	flag.Parse()
	dir := *dataDir
	if dir == "" {
		dir = defaultDataDir()
	}
	if dir == "" {
		fmt.Fprintln(os.Stderr, "omasiv-mcp: no data directory; pass --data-dir")
		os.Exit(2)
	}
	srv := newServer(dir, time.Now)
	if err := srv.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		fmt.Fprintln(os.Stderr, "omasiv-mcp:", err)
		os.Exit(1)
	}
}
