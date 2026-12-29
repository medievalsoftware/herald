package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/medievalsoftware/herald/internal/client"
	"github.com/medievalsoftware/herald/internal/config"
	"github.com/medievalsoftware/herald/internal/proxy"
	"github.com/medievalsoftware/herald/internal/tui"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "connect":
		if err := runConnect(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "herald: %v\n", err)
			os.Exit(1)
		}
	case "proxy":
		if err := runProxy(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "herald: %v\n", err)
			os.Exit(1)
		}
	default:
		usage()
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `Usage: herald <command> [flags] <server>

Commands:
  connect    Connect to an IRC server over WebSocket (TUI)
  proxy      TCP-to-WebSocket proxy for traditional IRC clients

Run 'herald <command> -help' for command-specific flags.
`)
}

func runConnect(args []string) error {
	fs := flag.NewFlagSet("connect", flag.ExitOnError)
	nick := fs.String("nick", "herald", "IRC nickname")
	pass := fs.String("pass", "", "Server password (sent via PASS during registration)")
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: herald connect [flags] wss://server\n\nFlags:\n")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 {
		fs.Usage()
		return fmt.Errorf("missing server address")
	}
	addr := fs.Arg(0)

	// -pass '${IRC_PASS}' keeps the password out of the process list, which
	// every local user can read. A literal password on the command line is not.
	password, err := tui.ExpandEnv(*pass)
	if err != nil {
		return fmt.Errorf("-pass: %w", err)
	}
	if password != "" && !client.PrivateTransport(addr) {
		return fmt.Errorf("-pass: %s is not encrypted, and the password would be readable on the network; use wss://", addr)
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	theme, err := config.LoadTheme(cfg.Theme)
	if err != nil {
		fmt.Fprintf(os.Stderr, "herald: %v, using defaults\n", err)
		theme = config.DefaultTheme()
	}
	tui.ApplyTheme(theme)
	m := tui.New(addr, *nick, password, cfg)
	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion())
	m.SetProgram(p)

	// Terminals do not agree on the width of some text, such as Hindi, joined
	// emoji, and soft hyphens. When a terminal draws a row wider than Herald
	// counted, the row wraps and the screen scrolls under the renderer. Old
	// rows then stay on screen, and the layout stays broken until a resize.
	// With automatic wrap off, the terminal cuts such a row at the right edge
	// and every other row stays in place.
	fmt.Print("\x1b[?7l")
	defer fmt.Print("\x1b[?7h")

	_, err = p.Run()
	return err
}

func runProxy(args []string) error {
	fs := flag.NewFlagSet("proxy", flag.ExitOnError)
	listen := fs.String("listen", "127.0.0.1:6667", "TCP listen address")
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: herald proxy [flags] wss://server\n\nFlags:\n")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 {
		fs.Usage()
		return fmt.Errorf("missing server address")
	}
	addr := fs.Arg(0)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sig
		cancel()
	}()

	// The proxy has no access control. Each client that can reach the listen
	// address gets a connection to the server from this machine.
	if host, _, err := net.SplitHostPort(*listen); err == nil && !client.LoopbackHost(host) {
		fmt.Fprintf(os.Stderr, "herald: warning: %s accepts connections from other machines, and the proxy does not authenticate them\n", *listen)
	}
	if !client.PrivateTransport(addr) {
		fmt.Fprintf(os.Stderr, "herald: warning: %s is not encrypted, and each password that a client sends would be readable on the network\n", addr)
	}

	fmt.Printf("Herald proxy: %s -> %s\n", *listen, addr)
	return proxy.Run(ctx, *listen, addr)
}
