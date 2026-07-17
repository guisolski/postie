// Command postie is a fast, keyboard-driven HTTP client for the terminal: a
// Postman-style TUI with collections, environment variables and curl import.
package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/gsolski/postie/internal/httpclient"
	"github.com/gsolski/postie/internal/store"
	"github.com/gsolski/postie/internal/tui"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "postie:", err)
		os.Exit(1)
	}
}

func run() error {
	dir := flag.String("dir", "", "data directory (overrides POSTIE_DIR and the default config dir)")
	flag.Parse()

	resolved, err := store.ResolveDir(*dir)
	if err != nil {
		return err
	}
	s, err := store.Open(resolved)
	if err != nil {
		return err
	}

	m := tui.New(s, httpclient.New())
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err = p.Run()
	return err
}
