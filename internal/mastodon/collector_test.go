package mastodon

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/osak/solvion/internal/collector"
)

// buildPageFixture はページネーションテスト用にステータスのJSONを生成する。
func buildPageFixture(ids []string) string {
	result := "["
	for i, id := range ids {
		if i > 0 {
			result += ","
		}
		result += fmt.Sprintf(`{
			"id": %q,
			"created_at": "2023-01-15T12:00:00Z",
			"in_reply_to_id": null,
			"in_reply_to_account_id": null,
			"sensitive": false,
			"spoiler_text": "",
			"visibility": "public",
			"language": "ja",
			"uri": "https://example.social/users/testuser/statuses/%s",
			"url": "https://example.social/@testuser/%s",
			"replies_count": 0,
			"reblogs_count": 0,
			"favourites_count": 0,
			"content": "<p>Test post %s</p>",
			"reblog": null,
			"account": {
				"id": "42",
				"username": "testuser",
				"acct": "testuser@example.social",
				"display_name": "Test User",
				"url": "https://example.social/@testuser"
			},
			"media_attachments": [],
			"mentions": [],
			"tags": [],
			"application": null
		}`, id, id, id, id)
	}
	result += "]"
	return result
}

const verifyCredentialsResponse = `{"id":"42","username":"testuser","acct":"testuser@example.social","display_name":"Test User","url":"https://example.social/@testuser"}`

func TestMastodonCollector_SinglePage(t *testing.T) {
	ctx := t.Context()

	page1 := buildPageFixture([]string{"1001", "1002", "1003"})

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/accounts/verify_credentials", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, verifyCredentialsResponse)
	})
	mux.HandleFunc("/api/v1/accounts/42/statuses", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, page1)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := &MastodonCollector{
		Client: NewClient(srv.URL, "token"),
	}

	items, err := c.Collect(ctx, "")
	if err != nil {
		t.Fatalf("Collect() error = %v", err)
	}
	if len(items) != 3 {
		t.Errorf("len(items) = %d, want 3", len(items))
	}
	if items[0].ID != "1001" {
		t.Errorf("items[0].ID = %q, want %q", items[0].ID, "1001")
	}
}

func TestMastodonCollector_Pagination(t *testing.T) {
	ctx := t.Context()

	page1 := buildPageFixture([]string{"2001", "2002"})
	page2 := buildPageFixture([]string{"2003", "2004"})
	page3 := buildPageFixture([]string{"2005"})

	callCount := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/accounts/verify_credentials", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, verifyCredentialsResponse)
	})
	mux.HandleFunc("/api/v1/accounts/42/statuses", func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.Header().Set("Content-Type", "application/json")
		maxID := r.URL.Query().Get("max_id")
		switch {
		case maxID == "":
			w.Header().Set("Link", fmt.Sprintf(`<%s/api/v1/accounts/42/statuses?max_id=2001>; rel="next"`, r.Host))
			fmt.Fprint(w, page1)
		case maxID == "2001":
			w.Header().Set("Link", fmt.Sprintf(`<%s/api/v1/accounts/42/statuses?max_id=2003>; rel="next"`, r.Host))
			fmt.Fprint(w, page2)
		case maxID == "2003":
			fmt.Fprint(w, page3)
		default:
			http.Error(w, "unexpected max_id: "+maxID, http.StatusBadRequest)
		}
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := &MastodonCollector{
		Client: NewClient(srv.URL, "token"),
	}

	items, err := c.Collect(ctx, "")
	if err != nil {
		t.Fatalf("Collect() error = %v", err)
	}
	if len(items) != 5 {
		t.Errorf("len(items) = %d, want 5", len(items))
	}
	if callCount != 3 {
		t.Errorf("callCount = %d, want 3 (3 pages)", callCount)
	}
	// Verify IDs in order
	expectedIDs := []string{"2001", "2002", "2003", "2004", "2005"}
	for i, id := range expectedIDs {
		if items[i].ID != id {
			t.Errorf("items[%d].ID = %q, want %q", i, items[i].ID, id)
		}
	}
}

func TestMastodonCollector_ContextCancellation(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/accounts/verify_credentials", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, verifyCredentialsResponse)
	})
	mux.HandleFunc("/api/v1/accounts/42/statuses", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Link", fmt.Sprintf(`<%s/api/v1/accounts/42/statuses?max_id=9999>; rel="next"`, r.Host))
		fmt.Fprint(w, buildPageFixture([]string{"9999"}))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := &MastodonCollector{
		Client: NewClient(srv.URL, "token"),
	}

	_, err := c.Collect(ctx, "")
	if err == nil {
		t.Fatal("expected error due to context cancellation, got nil")
	}
}

// Compile-time check: MastodonCollector implements collector.Collector.
var _ collector.Collector = (*MastodonCollector)(nil)

func TestMastodonCollector_ImplementsInterface(t *testing.T) {
	_ = t.Context()
	// The compile-time check above ensures interface satisfaction.
}
