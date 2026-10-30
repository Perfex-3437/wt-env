package env

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMergeFromBasePreservesLocalOverrides(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "base.env")
	target := filepath.Join(dir, "target.env")
	if err := os.WriteFile(base, []byte("PORT=3010\nAPI_URL=https://new.example\nNEW_FLAG=true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("PORT=3001\nAPI_URL=https://old.example\nLOCAL_ONLY=yes\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := WriteBaseline(target, 1); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("PORT=3001\nAPI_URL=https://local.example\nLOCAL_ONLY=yes\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	result, err := MergeFromBase(base, target)
	if err != nil {
		t.Fatal(err)
	}
	if result.Updated != 1 || result.Added != 1 || result.Preserved != 1 {
		t.Fatalf("unexpected result: %+v", result)
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	want := "PORT=3011\nAPI_URL=https://local.example\nLOCAL_ONLY=yes\nNEW_FLAG=true\n"
	if string(data) != want {
		t.Fatalf("merged output:\n%s\nwant:\n%s", data, want)
	}

	if err := os.WriteFile(base, []byte("PORT=3020\nAPI_URL=https://another.example\nNEW_FLAG=false\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := MergeFromBase(base, target); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "PORT=3021") || !strings.Contains(string(data), "API_URL=https://local.example") {
		t.Fatalf("local override was not preserved after repeated sync: %s", data)
	}
}

func TestMergeFromBaseAddsKeysToUnmanagedTarget(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "base.env")
	target := filepath.Join(dir, "target.env")
	if err := os.WriteFile(base, []byte("PORT=3000\nNEW_FLAG=true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("PORT=9999\nLOCAL_ONLY=yes\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	result, err := MergeFromBase(base, target)
	if err != nil {
		t.Fatal(err)
	}
	if result.Updated != 0 || result.Added != 1 || result.Preserved != 1 {
		t.Fatalf("unexpected result: %+v", result)
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	want := "PORT=9999\nLOCAL_ONLY=yes\nNEW_FLAG=true\n"
	if string(data) != want {
		t.Fatalf("merged output:\n%s\nwant:\n%s", data, want)
	}
}
