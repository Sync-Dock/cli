package cli

import (
	"context"
	"fmt"
	"io"
	"strings"
)

const usage = `syncdock synchronizes local folders through a Sync Dock server.

Usage:
  syncdock help
  syncdock version
`

func Run(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) error {
	_ = ctx
	_ = stderr

	command := "help"
	if len(args) > 0 {
		command = strings.TrimSpace(args[0])
	}

	switch command {
	case "", "help", "-h", "--help":
		_, err := io.WriteString(stdout, usage)
		return err
	case "version":
		_, err := fmt.Fprintln(stdout, "syncdock dev")
		return err
	default:
		return fmt.Errorf("unknown command %q\n\n%s", command, usage)
	}
}
