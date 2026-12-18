// Command term-f1 replays historical Formula 1 sessions in a terminal.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"

	"term-f1/internal/tui"
)

const version = "1.0.0"

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	if err := run(ctx, os.Args[1:]); err != nil && ctx.Err() == nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return tui.Run(ctx)
	}
	if len(args) == 1 {
		switch args[0] {
		case "--version":
			fmt.Println("term-f1", version)
			return nil
		case "-h", "--help", "help":
			fmt.Println("term-f1   Replay historical F1 sessions\n\n  term-f1.exe             Choose a session\n  term-f1.exe --version   Print version\n\nPress ? for keys in the app.")
			return nil
		}
	}
	return errors.New("run term-f1.exe --help for usage")
}
