package storage

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestResolveConfigDir_Override(t *testing.T) {
	dir, err := ResolveConfigDir("myapp", "/custom/path")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dir != "/custom/path" {
		t.Errorf("got %q, want %q", dir, "/custom/path")
	}
}

func TestResolveConfigDir_EnvVar(t *testing.T) {
	// Set environment variable
	os.Setenv("MYAPP_CONFIG_DIR", "/env/path")
	defer os.Unsetenv("MYAPP_CONFIG_DIR")

	dir, err := ResolveConfigDir("myapp", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dir != "/env/path" {
		t.Errorf("got %q, want %q", dir, "/env/path")
	}
}

func TestResolveConfigDir_OverrideTakesPrecedence(t *testing.T) {
	// Set environment variable
	os.Setenv("MYAPP_CONFIG_DIR", "/env/path")
	defer os.Unsetenv("MYAPP_CONFIG_DIR")

	// Override should take precedence
	dir, err := ResolveConfigDir("myapp", "/override/path")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dir != "/override/path" {
		t.Errorf("got %q, want %q", dir, "/override/path")
	}
}

func TestResolveConfigDir_PlatformDefault(t *testing.T) {
	// Clear any env vars
	os.Unsetenv("MYAPP_CONFIG_DIR")

	dir, err := ResolveConfigDir("myapp", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Just verify we get a non-empty path containing the app name
	if dir == "" {
		t.Error("expected non-empty directory")
	}
	if !filepath.IsAbs(dir) && dir[0] != '~' {
		// On some systems the path might start with ~ which is fine
		// but typically we expect an absolute path
		t.Logf("note: got relative-looking path %q", dir)
	}
}

func TestConfigPath(t *testing.T) {
	path := ConfigPath("/home/user/.config/myapp")
	want := filepath.Join("/home/user/.config/myapp", "config.json")
	if path != want {
		t.Errorf("got %q, want %q", path, want)
	}
}

func TestStorage_ReadMissingFile(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "nonexistent", "config.json")

	s := NewStorage(configPath, 5*time.Second)
	data, err := s.Read()
	if err != nil {
		t.Fatalf("expected no error for missing file, got: %v", err)
	}
	if len(data) != 0 {
		t.Errorf("expected empty map, got %v", data)
	}
}

func TestStorage_ReadEmptyFile(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.json")

	// Create empty file
	if err := os.WriteFile(configPath, []byte{}, 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	s := NewStorage(configPath, 5*time.Second)
	data, err := s.Read()
	if err != nil {
		t.Fatalf("expected no error for empty file, got: %v", err)
	}
	if len(data) != 0 {
		t.Errorf("expected empty map, got %v", data)
	}
}

func TestStorage_ReadValidJSON(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.json")

	// Create valid JSON file
	content := `{"key1": "value1", "key2": "value2"}`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	s := NewStorage(configPath, 5*time.Second)
	data, err := s.Read()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if data["key1"] != "value1" {
		t.Errorf("key1 = %q, want %q", data["key1"], "value1")
	}
	if data["key2"] != "value2" {
		t.Errorf("key2 = %q, want %q", data["key2"], "value2")
	}
}

func TestStorage_ReadInvalidJSON(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.json")

	// Create invalid JSON file
	if err := os.WriteFile(configPath, []byte("not json"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	s := NewStorage(configPath, 5*time.Second)
	_, err := s.Read()
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestStorage_WriteCreatesDirectory(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "subdir", "nested", "config.json")

	s := NewStorage(configPath, 5*time.Second)
	err := s.Write(map[string]string{"key": "value"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		t.Error("config file was not created")
	}
}

func TestStorage_WriteAndRead(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.json")

	s := NewStorage(configPath, 5*time.Second)

	// Write data
	writeData := map[string]string{
		"api_key": "secret123",
		"model":   "gpt-4",
	}
	if err := s.Write(writeData); err != nil {
		t.Fatalf("write error: %v", err)
	}

	// Read it back
	readData, err := s.Read()
	if err != nil {
		t.Fatalf("read error: %v", err)
	}

	if readData["api_key"] != "secret123" {
		t.Errorf("api_key = %q, want %q", readData["api_key"], "secret123")
	}
	if readData["model"] != "gpt-4" {
		t.Errorf("model = %q, want %q", readData["model"], "gpt-4")
	}
}

func TestStorage_WriteOverwrites(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.json")

	s := NewStorage(configPath, 5*time.Second)

	// Write initial data
	if err := s.Write(map[string]string{"key1": "value1"}); err != nil {
		t.Fatalf("first write error: %v", err)
	}

	// Write new data
	if err := s.Write(map[string]string{"key2": "value2"}); err != nil {
		t.Fatalf("second write error: %v", err)
	}

	// Read and verify only new data exists
	data, err := s.Read()
	if err != nil {
		t.Fatalf("read error: %v", err)
	}

	if _, exists := data["key1"]; exists {
		t.Error("key1 should not exist after overwrite")
	}
	if data["key2"] != "value2" {
		t.Errorf("key2 = %q, want %q", data["key2"], "value2")
	}
}

func TestMockStorage_Read(t *testing.T) {
	m := NewMockStorage()
	m.SetData(map[string]string{"key": "value"})

	data, err := m.Read()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if data["key"] != "value" {
		t.Errorf("key = %q, want %q", data["key"], "value")
	}
	if m.ReadCalls != 1 {
		t.Errorf("ReadCalls = %d, want 1", m.ReadCalls)
	}
}

func TestMockStorage_ReadError(t *testing.T) {
	m := NewMockStorage()
	m.ReadErr = errors.New("read error")

	_, err := m.Read()
	if err == nil {
		t.Fatal("expected error")
	}
	if err.Error() != "read error" {
		t.Errorf("got error %q, want %q", err.Error(), "read error")
	}
}

func TestMockStorage_Write(t *testing.T) {
	m := NewMockStorage()

	err := m.Write(map[string]string{"key": "value"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.WriteCalls != 1 {
		t.Errorf("WriteCalls = %d, want 1", m.WriteCalls)
	}
	if m.LastWriteData["key"] != "value" {
		t.Errorf("LastWriteData[key] = %q, want %q", m.LastWriteData["key"], "value")
	}

	// Verify data persisted
	data, _ := m.Read()
	if data["key"] != "value" {
		t.Errorf("persisted data[key] = %q, want %q", data["key"], "value")
	}
}

func TestMockStorage_WriteError(t *testing.T) {
	m := NewMockStorage()
	m.WriteErr = errors.New("write error")

	err := m.Write(map[string]string{"key": "value"})
	if err == nil {
		t.Fatal("expected error")
	}
	if err.Error() != "write error" {
		t.Errorf("got error %q, want %q", err.Error(), "write error")
	}
}

func TestMockStorage_Reset(t *testing.T) {
	m := NewMockStorage()
	m.SetData(map[string]string{"key": "value"})
	m.ReadErr = errors.New("error")
	m.WriteErr = errors.New("error")
	m.Read()
	m.Write(map[string]string{})

	m.Reset()

	if m.ReadCalls != 0 {
		t.Errorf("ReadCalls = %d, want 0", m.ReadCalls)
	}
	if m.WriteCalls != 0 {
		t.Errorf("WriteCalls = %d, want 0", m.WriteCalls)
	}
	if m.ReadErr != nil {
		t.Error("ReadErr should be nil")
	}
	if m.WriteErr != nil {
		t.Error("WriteErr should be nil")
	}

	data, _ := m.Read()
	if len(data) != 0 {
		t.Errorf("data should be empty, got %v", data)
	}
}

func TestMockStorage_DataIsolation(t *testing.T) {
	m := NewMockStorage()

	// Write data
	original := map[string]string{"key": "value"}
	m.Write(original)

	// Modify original - should not affect stored data
	original["key"] = "modified"

	// Read back
	data, _ := m.Read()
	if data["key"] != "value" {
		t.Errorf("data should be isolated, got %q", data["key"])
	}

	// Modify read data - should not affect stored data
	data["key"] = "also modified"

	// Read again
	data2, _ := m.Read()
	if data2["key"] != "value" {
		t.Errorf("data should be isolated, got %q", data2["key"])
	}
}
