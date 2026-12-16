package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestGetRetry(t *testing.T) {
	for _, ca := range []struct {
		name     string
		statuses []int
		attempts int
		calls    int
		status   int
	}{
		{
			name:     "success",
			statuses: []int{http.StatusOK},
			attempts: 3,
			calls:    1,
			status:   http.StatusOK,
		},
		{
			name:     "transient 5xx",
			statuses: []int{http.StatusGatewayTimeout, http.StatusBadGateway, http.StatusOK},
			attempts: 3,
			calls:    3,
			status:   http.StatusOK,
		},
		{
			name:     "persistent 5xx",
			statuses: []int{http.StatusGatewayTimeout},
			attempts: 3,
			calls:    3,
			status:   http.StatusGatewayTimeout,
		},
		{
			name:     "4xx is not retried",
			statuses: []int{http.StatusNotFound},
			attempts: 3,
			calls:    1,
			status:   http.StatusNotFound,
		},
	} {
		t.Run(ca.name, func(t *testing.T) {
			calls := 0
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				status := ca.statuses[min(calls, len(ca.statuses)-1)]
				calls++
				w.WriteHeader(status)
			}))
			defer s.Close()

			res, err := get(s.URL, ca.attempts, 0)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			defer res.Body.Close()

			if res.StatusCode != ca.status {
				t.Fatalf("unexpected status: got %d, want %d", res.StatusCode, ca.status)
			}
			if calls != ca.calls {
				t.Fatalf("unexpected calls: got %d, want %d", calls, ca.calls)
			}
		})
	}
}

func TestSafeArchivePath(t *testing.T) {
	baseDir := filepath.Clean(string(filepath.Separator) + filepath.Join("tmp", "base"))

	for _, ca := range []struct {
		name   string
		path   string
		ok     bool
		result string
	}{
		{
			name:   "simple file",
			path:   "dir/file",
			ok:     true,
			result: filepath.Join(baseDir, "dir", "file"),
		},
		{
			name: "parent traversal",
			path: "../file",
		},
		{
			name: "absolute path",
			path: "/etc/passwd",
		},
		{
			name: "empty path",
			path: "",
		},
		{
			name: "dot path",
			path: ".",
		},
	} {
		t.Run(ca.name, func(t *testing.T) {
			res, err := safeArchivePath(baseDir, ca.path)
			if ca.ok {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if res != ca.result {
					t.Fatalf("unexpected result: got %q, want %q", res, ca.result)
				}
			} else if err == nil {
				t.Fatalf("expected error")
			}
		})
	}
}
