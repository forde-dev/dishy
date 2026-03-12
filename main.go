package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/forde-dev/dishy/internal/collector"
	"github.com/forde-dev/dishy/internal/dish"
	"github.com/forde-dev/dishy/internal/ui"
)

const defaultDishAddr = "192.168.100.1:9200"

func main() {
	resolvedAddr := os.Getenv("DISHY_ADDR")
	if resolvedAddr == "" {
		resolvedAddr = defaultDishAddr
	}

	addr := flag.String("addr", resolvedAddr, "Starlink Dishy gRPC address (env: DISHY_ADDR)")
	interval := flag.Duration("interval", 1*time.Second, "Polling interval")
	flag.Parse()

	if err := run(*addr, *interval); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(addr string, interval time.Duration) error {
	// Context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle signals
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		cancel()
	}()

	// Create gRPC client
	client := dish.NewClient(addr)
	if err := client.Connect(); err != nil {
		return fmt.Errorf("connecting to dish at %s: %w", addr, err)
	}
	defer client.Close()

	// Start collector in background
	coll := collector.New(client, interval)
	go coll.Run(ctx)

	// Give collector a moment to get first sample
	time.Sleep(200 * time.Millisecond)

	// Start TUI
	model := ui.NewModel(coll, interval)
	p := tea.NewProgram(model, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		return fmt.Errorf("running TUI: %w", err)
	}

	return nil
}
