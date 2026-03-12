package mastodon

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/osak/solvion/internal/archive"
	"github.com/osak/solvion/internal/config"
)

func TestIntegration_MastodonCollector_SinglePage(t *testing.T) {
	fixture := fixtureStatuses(t)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/accounts/verify_credentials", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":"1","username":"testuser","acct":"testuser","display_name":"Test User","url":"https://example.social/@testuser"}`)
	})
	mux.HandleFunc("/api/v1/accounts/1/statuses", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(fixture)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	cfg := config.MastodonConfig{
		InstanceURL: srv.URL,
		AccessToken: "test-token",
	}
	col := NewMastodonCollector(cfg)

	ctx := t.Context()
	items, err := col.Collect(ctx, "")
	if err != nil {
		t.Fatalf("Collect() error = %v", err)
	}
	if len(items) != 2 {
		t.Errorf("len(items) = %d, want 2", len(items))
	}

	tmpDir := t.TempDir()
	w := archive.NewWriter(tmpDir)
	for _, item := range items {
		if err := w.Write(col.SourceName(), item); err != nil {
			t.Fatalf("Write() error = %v", err)
		}
	}

	outDir := filepath.Join(tmpDir, col.SourceName())
	entries, err := os.ReadDir(outDir)
	if err != nil {
		t.Fatalf("ReadDir(%q) error = %v", outDir, err)
	}
	// 2 statuses × 2 files (.txt + .json) = 4 files
	if len(entries) != 4 {
		t.Errorf("len(entries) = %d, want 4", len(entries))
	}

	// Verify each item produces non-empty .txt and .json files
	for _, item := range items {
		txtPath := filepath.Join(outDir, item.ID+".txt")
		jsonPath := filepath.Join(outDir, item.ID+".json")

		txtData, err := os.ReadFile(txtPath)
		if err != nil {
			t.Errorf("reading %q: %v", txtPath, err)
		} else if len(txtData) == 0 {
			t.Errorf("%q is empty", txtPath)
		}

		jsonData, err := os.ReadFile(jsonPath)
		if err != nil {
			t.Errorf("reading %q: %v", jsonPath, err)
		} else if len(jsonData) == 0 {
			t.Errorf("%q is empty", jsonPath)
		}
	}
}

func TestIntegration_MastodonCollector_Pagination(t *testing.T) {
	page1 := buildPageFixture([]string{"3001", "3002"})
	page2 := buildPageFixture([]string{"3003"})

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/accounts/verify_credentials", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":"1","username":"testuser","acct":"testuser","display_name":"Test User","url":"https://example.social/@testuser"}`)
	})
	mux.HandleFunc("/api/v1/accounts/1/statuses", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		maxID := r.URL.Query().Get("max_id")
		switch maxID {
		case "":
			w.Header().Set("Link", fmt.Sprintf(`<%s/api/v1/accounts/1/statuses?max_id=3001>; rel="next"`, r.Host))
			fmt.Fprint(w, page1)
		case "3001":
			fmt.Fprint(w, page2)
		default:
			http.Error(w, "unexpected max_id: "+maxID, http.StatusBadRequest)
		}
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	cfg := config.MastodonConfig{
		InstanceURL: srv.URL,
		AccessToken: "test-token",
	}
	col := NewMastodonCollector(cfg)

	ctx := t.Context()
	items, err := col.Collect(ctx, "")
	if err != nil {
		t.Fatalf("Collect() error = %v", err)
	}
	if len(items) != 3 {
		t.Errorf("len(items) = %d, want 3", len(items))
	}

	tmpDir := t.TempDir()
	w := archive.NewWriter(tmpDir)
	for _, item := range items {
		if err := w.Write(col.SourceName(), item); err != nil {
			t.Fatalf("Write() error = %v", err)
		}
	}

	outDir := filepath.Join(tmpDir, col.SourceName())
	entries, err := os.ReadDir(outDir)
	if err != nil {
		t.Fatalf("ReadDir(%q) error = %v", outDir, err)
	}
	// 3 statuses × 2 files (.txt + .json) = 6 files
	if len(entries) != 6 {
		t.Errorf("len(entries) = %d, want 6 (.txt + .json for 3 statuses)", len(entries))
	}
}
