package steam

import (
	"os"
	"path/filepath"
)

func init() {
	homeDir, _ := os.UserHomeDir()
	CacheRoot = filepath.Join(homeDir, "Library", "Application Support", "Steam", "appcache")
	imgRoot = filepath.Join(CacheRoot, "librarycache")
}
