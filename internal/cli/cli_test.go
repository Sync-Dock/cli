package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRunHelp(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := Run(context.Background(), []string{"help"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run() failed: %v", err)
	}

	if !strings.Contains(stdout.String(), "Usage:") {
		t.Fatalf("expected usage output, got %q", stdout.String())
	}
}

func TestRunUnknownCommand(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := Run(context.Background(), []string{"nope"}, &stdout, &stderr); err == nil {
		t.Fatal("expected unknown command to fail")
	}
}

func TestRunRegister(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/auth/register" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var request struct {
			Email          string `json:"email"`
			DeviceName     string `json:"device_name"`
			DevicePlatform string `json:"device_platform"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if request.Email != "user@example.com" {
			t.Fatalf("unexpected email: %q", request.Email)
		}
		writeJSON(t, w, http.StatusCreated, map[string]string{
			"user_id":      "user-1",
			"device_id":    "device-1",
			"device_token": "sd_token",
		})
	}))
	defer server.Close()
	t.Setenv("SYNCDOCK_SERVER_URL", server.URL)

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	err := Run(context.Background(), []string{
		"register",
		"--email", "user@example.com",
		"--password", "correct horse battery staple",
		"--device-name", "Laptop",
		"--device-platform", "darwin",
	}, &stdout, &stderr)
	if err != nil {
		t.Fatalf("Run() failed: %v", err)
	}

	if !strings.Contains(stdout.String(), `"device_token":"sd_token"`) {
		t.Fatalf("unexpected stdout: %s", stdout.String())
	}
}

func TestRunRegisterRequiresFlags(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := Run(context.Background(), []string{"register"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected register without flags to fail")
	}
	if !strings.Contains(err.Error(), "register requires") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRunFolderCreate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/folders" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer sd_token" {
			t.Fatalf("unexpected authorization header: %q", got)
		}
		var request struct {
			Name string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if request.Name != "Documents" {
			t.Fatalf("unexpected folder name: %q", request.Name)
		}
		writeJSON(t, w, http.StatusCreated, map[string]string{
			"id":      "folder-1",
			"user_id": "user-1",
			"name":    "Documents",
		})
	}))
	defer server.Close()
	t.Setenv("SYNCDOCK_SERVER_URL", server.URL)
	t.Setenv("SYNCDOCK_DEVICE_TOKEN", "sd_token")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	err := Run(context.Background(), []string{"folder", "create", "--name", "Documents"}, &stdout, &stderr)
	if err != nil {
		t.Fatalf("Run() failed: %v", err)
	}

	if !strings.Contains(stdout.String(), `"id":"folder-1"`) {
		t.Fatalf("unexpected stdout: %s", stdout.String())
	}
}

func writeJSON(t *testing.T, w http.ResponseWriter, status int, payload any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		t.Fatalf("encode response: %v", err)
	}
}
