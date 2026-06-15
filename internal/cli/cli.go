package cli

import (
	"context"
	"encoding/json"
	"flag"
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
  syncdock register --email <email> --password <password> --device-name <name> --device-platform <platform> [--display-name <name>]
  syncdock folder create --name <name>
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
	case "register":
		return runRegister(ctx, args[1:], stdout, stderr)
	case "device":
		return runDevice(ctx, args[1:], stdout)
	case "folder":
		return runFolder(ctx, args[1:], stdout, stderr)
	default:
		return fmt.Errorf("unknown command %q\n\n%s", command, usage)
	}
}

func runRegister(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) error {
	flags := flag.NewFlagSet("register", flag.ContinueOnError)
	flags.SetOutput(stderr)
	email := flags.String("email", "", "user email")
	password := flags.String("password", "", "user password")
	displayName := flags.String("display-name", "", "display name")
	deviceName := flags.String("device-name", "", "device name")
	devicePlatform := flags.String("device-platform", "", "device platform")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *email == "" || *password == "" || *deviceName == "" || *devicePlatform == "" {
		return fmt.Errorf("register requires --email, --password, --device-name, and --device-platform")
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	client := api.NewClient(cfg.ServerURL)
	response, err := client.Register(ctx, api.RegisterRequest{
		Email:          *email,
		Password:       *password,
		DisplayName:    *displayName,
		DeviceName:     *deviceName,
		DevicePlatform: *devicePlatform,
	})
	if err != nil {
		return err
	}

	return json.NewEncoder(stdout).Encode(response)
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

func runFolder(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) error {
	if len(args) == 0 || args[0] != "create" {
		return fmt.Errorf("unknown folder command\n\n%s", usage)
	}

	flags := flag.NewFlagSet("folder create", flag.ContinueOnError)
	flags.SetOutput(stderr)
	name := flags.String("name", "", "folder name")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if *name == "" {
		return fmt.Errorf("folder create requires --name")
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	client := api.NewClient(cfg.ServerURL, api.WithDeviceToken(cfg.DeviceToken))
	response, err := client.CreateFolder(ctx, api.CreateFolderRequest{Name: *name})
	if err != nil {
		return err
	}

	return json.NewEncoder(stdout).Encode(response)
}
