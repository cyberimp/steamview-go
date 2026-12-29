//go:build !windows

// Importing steam on Windows requires a local Steam registry entry.
package main

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"testing/fstest"
)

func TestServeFSCached(t *testing.T) {
	oldSums := sumsMap
	t.Cleanup(func() { sumsMap = oldSums })
	sumsMap = map[string]string{"/": "home", "/style.css": "style"}
	files := fstest.MapFS{
		"index.html": {Data: []byte("home")},
		"about.html": {Data: []byte("about")},
		"style.css":  {Data: []byte("body {}")},
	}
	handler := serveFSCached(http.FileServer(http.FS(files)))

	for _, tc := range []struct {
		name, url, ifNoneMatch string
		status                 int
		cache                  string
		etag                   []string
	}{
		{"home", "/", "", http.StatusOK, "no-cache", []string{`"home"`}},
		{"query", "/?x=1", "", http.StatusOK, "no-cache", []string{`"home"`}},
		{"unlisted HTML", "/about.html", "", http.StatusOK, "no-cache", nil},
		{"stylesheet", "/style.css", "", http.StatusOK, "public, max-age=2592000", []string{`"style"`}},
		{"clean path", "/./style.css", "", http.StatusOK, "public, max-age=2592000", []string{`"style"`}},
		{"unchanged", "/", `"home"`, http.StatusNotModified, "no-cache", []string{`"home"`}},
		{"updated", "/", `"old"`, http.StatusOK, "no-cache", []string{`"home"`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.url, nil)
			if tc.ifNoneMatch != "" {
				req.Header.Set("If-None-Match", tc.ifNoneMatch)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.status {
				t.Errorf("status = %d, want %d", rec.Code, tc.status)
			}
			if got := rec.Header().Get("Cache-Control"); got != tc.cache {
				t.Errorf("Cache-Control = %q, want %q", got, tc.cache)
			}
			if got := rec.Header().Values("ETag"); !slices.Equal(got, tc.etag) {
				t.Errorf("ETag = %q, want %q", got, tc.etag)
			}
		})
	}
}
