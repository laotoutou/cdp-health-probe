package main

import (
	"context"
	"fmt"
	"os"

	cdphealth "github.com/laotoutou/cdp-health-probe"
)

func main() {
	endpoint := os.Getenv("CDP_WS_URL")
	if endpoint == "" {
		fmt.Fprintln(os.Stderr, "Set CDP_WS_URL to a browser-level Chrome WebSocket URL.")
		os.Exit(2)
	}
	report, err := cdphealth.Check(context.Background(), endpoint)
	fmt.Printf("WebSocket upgrade: %s\nBrowser command: %s (%s)\nIsolated tab: %s\n", report.Upgrade, report.Browser, report.Product, report.Tab)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
