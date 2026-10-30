package env

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOffsetPorts(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	input := "# keep this\nPORT=3000\nVITE_PORT=5173 # frontend\nAPP_PORT=\"8080\"\nAPI_URL=http://localhost:3000\nEXPORT_PORT=not-a-number\nexport DEBUG_PORT='9000'\n"
	if err := os.WriteFile(path, []byte(input), 0o600); err != nil {
		t.Fatal(err)
	}

	updated, err := OffsetPorts(path, 2)
	if err != nil {
		t.Fatal(err)
	}
	if updated != 4 {
		t.Fatalf("updated = %d, want 4", updated)
	}
	output, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := "# keep this\nPORT=3002\nVITE_PORT=5175 # frontend\nAPP_PORT=\"8082\"\nAPI_URL=http://localhost:3000\nEXPORT_PORT=not-a-number\nexport DEBUG_PORT='9002'\n"
	if string(output) != want {
		t.Fatalf("output mismatch:\n%s\nwant:\n%s", output, want)
	}
}

func TestOffsetPortsRejectsNegativeOffset(t *testing.T) {
	_, err := OffsetPorts(filepath.Join(t.TempDir(), ".env"), -1)
	if err == nil {
		t.Fatal("expected negative offset error")
	}
}
