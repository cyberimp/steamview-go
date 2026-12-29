// Package steam provides detection of current running game and serving cache folder
package steam

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
)

var (
	imgRoot   string
	CacheRoot string
)

func findCacheImage(appID, kind string) string {
	appDir := filepath.Join(imgRoot, appID)

	fileName := "logo.png"
	if kind == "hero" {
		fileName = "library_hero.jpg"
	}

	// 1. Проверяем <appid>/<hash>/<fileName> (актуальная структура с папками-хешами)
	hashPattern := filepath.Join(appDir, "*", fileName)
	if matches, err := filepath.Glob(hashPattern); err == nil {
		if len(matches) == 1 {
			return matches[0]
		}

		var newest os.FileInfo
		var newestPath string
		for _, match := range matches {
			info, err := os.Stat(match)
			if err != nil || !info.Mode().IsRegular() {
				continue
			}
			if newest == nil || info.ModTime().After(newest.ModTime()) {
				newest, newestPath = info, match
			}
		}
		if newest != nil {
			return newestPath
		}
	}

	// 2. Проверяем напрямую <appid>/<fileName> (если папки-хеша нет)
	directPath := filepath.Join(appDir, fileName)
	if _, err := os.Stat(directPath); err == nil {
		return directPath
	}

	return ""
}

func ServeCache(w http.ResponseWriter, r *http.Request) {
	d, f := path.Split(r.URL.Path)
	if d != "/cache/" {
		http.NotFound(w, r)
		return
	}

	split := regexp.MustCompile(`^(hero|logo)_(\d+)\.(jpg|png)$`)
	parse := split.FindStringSubmatch(f)
	if parse == nil {
		http.NotFound(w, r)
		return
	}

	fullPath := findCacheImage(parse[2], parse[1])
	if fullPath == "" {
		http.NotFound(w, r)
		return
	}

	http.ServeFile(w, r, fullPath)
}
