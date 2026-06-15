package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

var ErrMissingDeviceToken = errors.New("device token is required")

type Error struct {
	StatusCode int
	Message    string
}

func (e Error) Error() string {
	if e.Message == "" {
		return fmt.Sprintf("api request failed with status %d", e.StatusCode)
	}
	return fmt.Sprintf("api request failed with status %d: %s", e.StatusCode, e.Message)
}

func decodeAPIError(response *http.Response) error {
	var payload struct {
		Error string `json:"error"`
	}
	_ = json.NewDecoder(response.Body).Decode(&payload)
	return Error{
		StatusCode: response.StatusCode,
		Message:    payload.Error,
	}
}
