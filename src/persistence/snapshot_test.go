package persistence

import (
	"Clavis/src/store"
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "snapshot.clv")
	want := store.Snapshot{Entries: []store.SnapshotEntry{
		{Key: "a", Value: []byte("value"), ExpiresAt: 0},
		{Key: "b", Value: []byte{0, 1, 2}, ExpiresAt: 123},
	}}

	if err := Save(path, want); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Load() = %#v, want %#v", got, want)
	}
}

func TestLoadRejectsChecksumMismatch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "snapshot.clv")
	if err := Save(path, store.Snapshot{}); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	data[len(data)-1] ^= 1
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if _, err := Load(path); !errors.Is(err, ErrChecksumMismatch) {
		t.Fatalf("Load() error = %v, want %v", err, ErrChecksumMismatch)
	}
}

func TestLoadRejectsDeclaredKeyLengthBeforeAllocation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "snapshot.clv")
	var data bytes.Buffer
	header := FileHeader{MagicBytes: magicBytes, Version: currentVersion}
	if err := binary.Write(&data, binary.LittleEndian, header); err != nil {
		t.Fatalf("writing header: %v", err)
	}
	if err := binary.Write(&data, binary.LittleEndian, uint32(1)); err != nil {
		t.Fatalf("writing entry count: %v", err)
	}
	if err := binary.Write(&data, binary.LittleEndian, uint32(store.MaxStringSize)); err != nil {
		t.Fatalf("writing key length: %v", err)
	}
	data.Write(make([]byte, 17))
	if err := os.WriteFile(path, data.Bytes(), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if _, err := Load(path); !errors.Is(err, ErrInvalidSnapshot) {
		t.Fatalf("Load() error = %v, want %v", err, ErrInvalidSnapshot)
	}
}
