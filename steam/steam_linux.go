package steam

import (
	"os"
	"path/filepath"
)

func init() {
	homeDir, _ := os.UserHomeDir()
	CacheRoot = filepath.Join(homeDir, ".steam", "steam", "appcache")
	imgRoot = filepath.Join(CacheRoot, "librarycache")
}
