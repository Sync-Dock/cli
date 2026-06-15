package state

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

type State struct {
	Version int                    `json:"version"`
	Folders map[string]FolderState `json:"folders"`
	Files   map[string]FileState   `json:"files"`
}

type FolderState struct {
	ID        string `json:"id"`
	RootPath  string `json:"root_path"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
}

type FileState struct {
	FolderID       string `json:"folder_id"`
	Path           string `json:"path"`
	ContentHash    string `json:"content_hash"`
	SizeBytes      int64  `json:"size_bytes"`
	MtimeUnixNano  int64  `json:"mtime_unix_nano"`
	FileVersionID  string `json:"file_version_id,omitempty"`
	Conflict       bool   `json:"conflict,omitempty"`
	LastObservedAt string `json:"last_observed_at"`
}

type Store struct {
	path string
}

func NewStore(path string) *Store {
	return &Store{path: path}
}

func (s *Store) Load() (State, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return New(), nil
		}
		return State{}, err
	}

	var state State
	if err := json.Unmarshal(data, &state); err != nil {
		return State{}, err
	}
	state.ensure()
	return state, nil
}

func (s *Store) Save(state State) error {
	state.ensure()
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmpPath := s.path + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmpPath, s.path)
}

func New() State {
	state := State{Version: 1}
	state.ensure()
	return state
}

func (s *State) PutFolder(folder FolderState) {
	s.ensure()
	if folder.CreatedAt == "" {
		folder.CreatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	}
	s.Folders[folder.ID] = folder
}

func (s *State) PutFile(file FileState) {
	s.ensure()
	file.LastObservedAt = time.Now().UTC().Format(time.RFC3339Nano)
	s.Files[fileKey(file.FolderID, file.Path)] = file
}

func (s *State) ensure() {
	if s.Version == 0 {
		s.Version = 1
	}
	if s.Folders == nil {
		s.Folders = make(map[string]FolderState)
	}
	if s.Files == nil {
		s.Files = make(map[string]FileState)
	}
}

func fileKey(folderID, path string) string {
	return folderID + "\x00" + path
}
