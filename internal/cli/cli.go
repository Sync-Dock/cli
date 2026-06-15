package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/Sync-Dock/cli/internal/api"
	"github.com/Sync-Dock/cli/internal/config"
)

const usage = `syncdock synchronizes local folders through a Sync Dock server.

Usage:
  syncdock help
  syncdock version
  syncdock device current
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
	case "device":
		return runDevice(ctx, args[1:], stdout)
	default:
		return fmt.Errorf("unknown command %q\n\n%s", command, usage)
	}
}

func runDevice(ctx context.Context, args []string, stdout io.Writer) error {
	if len(args) == 0 || args[0] != "current" {
		return fmt.Errorf("unknown device command\n\n%s", usage)
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	client := api.NewClient(cfg.ServerURL, api.WithDeviceToken(cfg.DeviceToken))
	device, err := client.CurrentDevice(ctx)
	if err != nil {
		return err
	}

	return json.NewEncoder(stdout).Encode(device)
}
