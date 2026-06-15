package state

import (
	"path/filepath"
	"testing"
)

func TestStoreLoadMissingReturnsEmptyState(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "state.json"))

	state, err := store.Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}
	if state.Version != 1 {
		t.Fatalf("unexpected version: %d", state.Version)
	}
	if len(state.Folders) != 0 {
		t.Fatalf("unexpected folders: %v", state.Folders)
	}
}

func TestStoreSaveAndLoad(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "nested", "state.json"))
	state := New()
	state.PutFolder(FolderState{ID: "folder-1", RootPath: "/tmp/docs", Name: "Documents"})
	state.PutFile(FileState{
		FolderID:      "folder-1",
		Path:          "file.txt",
		ContentHash:   "hash",
		SizeBytes:     12,
		MtimeUnixNano: 123,
	})

	if err := store.Save(state); err != nil {
		t.Fatalf("Save() failed: %v", err)
	}

	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}
	if loaded.Folders["folder-1"].Name != "Documents" {
		t.Fatalf("unexpected folder: %+v", loaded.Folders["folder-1"])
	}
	if loaded.Files[fileKey("folder-1", "file.txt")].ContentHash != "hash" {
		t.Fatalf("unexpected file state: %+v", loaded.Files)
	}
}
