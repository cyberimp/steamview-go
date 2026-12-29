//go:build !windows

// On Windows, package initialization requires a Steam registry entry.

package steam

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFindCacheImage(t *testing.T) {
	oldRoot := imgRoot
	imgRoot = t.TempDir()
	t.Cleanup(func() { imgRoot = oldRoot })

	writeLogo := func(hash string, modified time.Time) string {
		t.Helper()
		dir := filepath.Join(imgRoot, "123", hash)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		name := filepath.Join(dir, "logo.png")
		if err := os.WriteFile(name, nil, 0644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(name, modified, modified); err != nil {
			t.Fatal(err)
		}
		return name
	}

	base := time.Unix(1700000000, 0)
	first := writeLogo("aaa", base)
	if got := findCacheImage("123", "logo"); got != first {
		t.Fatalf("single hash: got %q, want %q", got, first)
	}

	newest := writeLogo("bbb", base.Add(time.Hour))
	writeLogo("ccc", base)
	if got := findCacheImage("123", "logo"); got != newest {
		t.Fatalf("multiple hashes: got %q, want %q", got, newest)
	}
}
