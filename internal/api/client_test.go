package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegister(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/auth/register" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var request RegisterRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if request.Email != "user@example.com" {
			t.Fatalf("unexpected email: %q", request.Email)
		}
		writeTestJSON(t, w, http.StatusCreated, RegisterResponse{
			UserID:      "user-1",
			DeviceID:    "device-1",
			DeviceToken: "sd_token",
		})
	}))
	defer server.Close()

	client := NewClient(server.URL)
	response, err := client.Register(context.Background(), RegisterRequest{
		Email:          "user@example.com",
		Password:       "correct horse battery staple",
		DeviceName:     "Laptop",
		DevicePlatform: "darwin",
	})
	if err != nil {
		t.Fatalf("Register() failed: %v", err)
	}
	if response.DeviceToken != "sd_token" {
		t.Fatalf("unexpected token: %q", response.DeviceToken)
	}
}

func TestCurrentDeviceUsesBearerToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer sd_token" {
			t.Fatalf("unexpected authorization header: %q", got)
		}
		writeTestJSON(t, w, http.StatusOK, CurrentDeviceResponse{
			UserID:   "user-1",
			DeviceID: "device-1",
			Name:     "Laptop",
			Platform: "darwin",
		})
	}))
	defer server.Close()

	client := NewClient(server.URL, WithDeviceToken("sd_token"))
	response, err := client.CurrentDevice(context.Background())
	if err != nil {
		t.Fatalf("CurrentDevice() failed: %v", err)
	}
	if response.DeviceID != "device-1" {
		t.Fatalf("unexpected device id: %q", response.DeviceID)
	}
}

func TestCurrentDeviceRequiresToken(t *testing.T) {
	client := NewClient("http://localhost")

	_, err := client.CurrentDevice(context.Background())
	if !errors.Is(err, ErrMissingDeviceToken) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCreateFolder(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/folders" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer sd_token" {
			t.Fatalf("unexpected authorization header: %q", got)
		}
		var request CreateFolderRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if request.Name != "Documents" {
			t.Fatalf("unexpected folder name: %q", request.Name)
		}
		writeTestJSON(t, w, http.StatusCreated, CreateFolderResponse{
			ID:     "folder-1",
			UserID: "user-1",
			Name:   "Documents",
		})
	}))
	defer server.Close()

	client := NewClient(server.URL, WithDeviceToken("sd_token"))
	response, err := client.CreateFolder(context.Background(), CreateFolderRequest{Name: "Documents"})
	if err != nil {
		t.Fatalf("CreateFolder() failed: %v", err)
	}
	if response.ID != "folder-1" {
		t.Fatalf("unexpected folder id: %q", response.ID)
	}
}

func TestPrepareUpload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer sd_token" {
			t.Fatalf("unexpected authorization header: %q", got)
		}
		var request PrepareUploadRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if request.BaseVersionID != "version-1" {
			t.Fatalf("unexpected base version id: %q", request.BaseVersionID)
		}
		writeTestJSON(t, w, http.StatusCreated, PrepareUploadResponse{
			ID:          "upload-1",
			UploadURL:   "https://upload.example",
			StorageKey:  "uploads/user-1/object",
			ExpiresAt:   "2026-06-15T00:00:00Z",
			ContentType: "text/plain",
		})
	}))
	defer server.Close()

	client := NewClient(server.URL, WithDeviceToken("sd_token"))
	response, err := client.PrepareUpload(context.Background(), PrepareUploadRequest{
		FolderID:       "folder-1",
		Path:           "docs/file.txt",
		ContentHash:    "hash",
		SizeBytes:      12,
		ContentType:    "text/plain",
		BaseVersionID:  "version-1",
		IdempotencyKey: "idem-1",
	})
	if err != nil {
		t.Fatalf("PrepareUpload() failed: %v", err)
	}
	if response.ID != "upload-1" {
		t.Fatalf("unexpected upload id: %q", response.ID)
	}
}

func TestAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeTestJSON(t, w, http.StatusConflict, map[string]string{"error": "already exists"})
	}))
	defer server.Close()

	client := NewClient(server.URL)
	_, err := client.Register(context.Background(), RegisterRequest{})

	var apiErr Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected api error, got %v", err)
	}
	if apiErr.StatusCode != http.StatusConflict {
		t.Fatalf("unexpected status: %d", apiErr.StatusCode)
	}
	if apiErr.Message != "already exists" {
		t.Fatalf("unexpected message: %q", apiErr.Message)
	}
}

func writeTestJSON(t *testing.T, w http.ResponseWriter, status int, payload any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		t.Fatalf("encode response: %v", err)
	}
}
