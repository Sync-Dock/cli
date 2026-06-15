package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type Client struct {
	baseURL     string
	deviceToken string
	httpClient  *http.Client
}

type Option func(*Client)

func NewClient(baseURL string, options ...Option) *Client {
	client := &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: http.DefaultClient,
	}
	for _, option := range options {
		option(client)
	}
	return client
}

func WithDeviceToken(token string) Option {
	return func(client *Client) {
		client.deviceToken = strings.TrimSpace(token)
	}
}

func WithHTTPClient(httpClient *http.Client) Option {
	return func(client *Client) {
		if httpClient != nil {
			client.httpClient = httpClient
		}
	}
}

func (c *Client) Register(ctx context.Context, request RegisterRequest) (RegisterResponse, error) {
	var response RegisterResponse
	if err := c.doJSON(ctx, http.MethodPost, "/v1/auth/register", request, &response, false); err != nil {
		return RegisterResponse{}, err
	}
	return response, nil
}

func (c *Client) CurrentDevice(ctx context.Context) (CurrentDeviceResponse, error) {
	var response CurrentDeviceResponse
	if err := c.doJSON(ctx, http.MethodGet, "/v1/devices/current", nil, &response, true); err != nil {
		return CurrentDeviceResponse{}, err
	}
	return response, nil
}

func (c *Client) CreateFolder(ctx context.Context, request CreateFolderRequest) (CreateFolderResponse, error) {
	var response CreateFolderResponse
	if err := c.doJSON(ctx, http.MethodPost, "/v1/folders", request, &response, true); err != nil {
		return CreateFolderResponse{}, err
	}
	return response, nil
}

func (c *Client) PrepareUpload(ctx context.Context, request PrepareUploadRequest) (PrepareUploadResponse, error) {
	var response PrepareUploadResponse
	if err := c.doJSON(ctx, http.MethodPost, "/v1/uploads/prepare", request, &response, true); err != nil {
		return PrepareUploadResponse{}, err
	}
	return response, nil
}

func (c *Client) doJSON(ctx context.Context, method string, path string, requestBody any, responseBody any, authenticated bool) error {
	var body io.Reader
	if requestBody != nil {
		encoded, err := json.Marshal(requestBody)
		if err != nil {
			return fmt.Errorf("encode request: %w", err)
		}
		body = bytes.NewReader(encoded)
	}

	request, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	request.Header.Set("Accept", "application/json")
	if requestBody != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if authenticated {
		if c.deviceToken == "" {
			return ErrMissingDeviceToken
		}
		request.Header.Set("Authorization", "Bearer "+c.deviceToken)
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return decodeAPIError(response)
	}
	if responseBody == nil {
		return nil
	}
	if err := json.NewDecoder(response.Body).Decode(responseBody); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}
