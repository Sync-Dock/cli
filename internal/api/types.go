package api

type RegisterRequest struct {
	Email          string `json:"email"`
	Password       string `json:"password"`
	DisplayName    string `json:"display_name,omitempty"`
	DeviceName     string `json:"device_name"`
	DevicePlatform string `json:"device_platform"`
}

type RegisterResponse struct {
	UserID      string `json:"user_id"`
	DeviceID    string `json:"device_id"`
	DeviceToken string `json:"device_token"`
}

type CurrentDeviceResponse struct {
	UserID   string `json:"user_id"`
	DeviceID string `json:"device_id"`
	Name     string `json:"name"`
	Platform string `json:"platform"`
}

type CreateFolderRequest struct {
	Name string `json:"name"`
}

type CreateFolderResponse struct {
	ID     string `json:"id"`
	UserID string `json:"user_id"`
	Name   string `json:"name"`
}

type PrepareUploadRequest struct {
	FolderID       string `json:"folder_id"`
	Path           string `json:"path"`
	ContentHash    string `json:"content_hash"`
	SizeBytes      int64  `json:"size_bytes"`
	ContentType    string `json:"content_type,omitempty"`
	BaseVersionID  string `json:"base_version_id,omitempty"`
	IdempotencyKey string `json:"idempotency_key"`
}

type PrepareUploadResponse struct {
	ID          string `json:"id"`
	UploadURL   string `json:"upload_url"`
	StorageKey  string `json:"storage_key"`
	ExpiresAt   string `json:"expires_at"`
	ContentType string `json:"content_type"`
}
