package mastodon

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func fixtureStatuses(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile("../../testdata/mastodon/statuses.json")
	if err != nil {
		t.Fatalf("reading fixture: %v", err)
	}
	return data
}

func newTestClient(serverURL string) *Client {
	return NewClient(serverURL, "test-token", slog.Default())
}

func TestGetAccountStatuses_Basic(t *testing.T) {
	ctx := t.Context()

	fixture := fixtureStatuses(t)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(fixture)
	}))
	defer srv.Close()

	client := newTestClient(srv.URL)
	statuses, nextMaxID, err := client.GetAccountStatuses(ctx, "42", GetStatusesOptions{
		Limit:          40,
		ExcludeReblogs: true,
	})
	if err != nil {
		t.Fatalf("GetAccountStatuses() error = %v", err)
	}
	if len(statuses) != 2 {
		t.Errorf("len(statuses) = %d, want 2", len(statuses))
	}
	if nextMaxID != "" {
		t.Errorf("nextMaxID = %q, want empty (no Link header)", nextMaxID)
	}
	if statuses[0].ID != "109654321234567890" {
		t.Errorf("statuses[0].ID = %q, want %q", statuses[0].ID, "109654321234567890")
	}
	if statuses[1].ID != "109654321234567891" {
		t.Errorf("statuses[1].ID = %q, want %q", statuses[1].ID, "109654321234567891")
	}
}

func TestGetAccountStatuses_LinkHeaderPagination(t *testing.T) {
	ctx := t.Context()

	fixture := fixtureStatuses(t)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Link", fmt.Sprintf(`<%s/api/v1/accounts/42/statuses?max_id=109000000000000000>; rel="next", <%s/api/v1/accounts/42/statuses?since_id=109999999999999999>; rel="prev"`, r.Host, r.Host))
		w.Write(fixture)
	}))
	defer srv.Close()

	client := newTestClient(srv.URL)
	_, nextMaxID, err := client.GetAccountStatuses(ctx, "42", GetStatusesOptions{Limit: 40})
	if err != nil {
		t.Fatalf("GetAccountStatuses() error = %v", err)
	}
	if nextMaxID != "109000000000000000" {
		t.Errorf("nextMaxID = %q, want %q", nextMaxID, "109000000000000000")
	}
}

func TestGetAccountStatuses_QueryParams(t *testing.T) {
	ctx := t.Context()

	fixture := fixtureStatuses(t)
	var capturedQuery string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.Write(fixture)
	}))
	defer srv.Close()

	client := newTestClient(srv.URL)
	_, _, err := client.GetAccountStatuses(ctx, "42", GetStatusesOptions{
		SinceID:        "100",
		MaxID:          "200",
		Limit:          40,
		ExcludeReblogs: true,
	})
	if err != nil {
		t.Fatalf("GetAccountStatuses() error = %v", err)
	}

	q, _ := parseQueryString(capturedQuery)
	if q["since_id"] != "100" {
		t.Errorf("since_id = %q, want %q", q["since_id"], "100")
	}
	if q["max_id"] != "200" {
		t.Errorf("max_id = %q, want %q", q["max_id"], "200")
	}
	if q["limit"] != "40" {
		t.Errorf("limit = %q, want %q", q["limit"], "40")
	}
	if q["exclude_reblogs"] != "true" {
		t.Errorf("exclude_reblogs = %q, want %q", q["exclude_reblogs"], "true")
	}
}

func TestGetAccountStatuses_HTTPError(t *testing.T) {
	ctx := t.Context()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer srv.Close()

	client := newTestClient(srv.URL)
	_, _, err := client.GetAccountStatuses(ctx, "42", GetStatusesOptions{})
	if err == nil {
		t.Fatal("expected error for HTTP 404, got nil")
	}
}

func TestParseLinkNextMaxID(t *testing.T) {
	_ = t.Context()

	tests := []struct {
		name       string
		linkHeader string
		wantMaxID  string
	}{
		{
			name:       "empty header",
			linkHeader: "",
			wantMaxID:  "",
		},
		{
			name:       "next link present",
			linkHeader: `<https://example.social/api/v1/accounts/1/statuses?max_id=109>; rel="next"`,
			wantMaxID:  "109",
		},
		{
			name:       "both prev and next",
			linkHeader: `<https://example.social/api/v1/accounts/1/statuses?max_id=109>; rel="next", <https://example.social/api/v1/accounts/1/statuses?since_id=200>; rel="prev"`,
			wantMaxID:  "109",
		},
		{
			name:       "no next link",
			linkHeader: `<https://example.social/api/v1/accounts/1/statuses?since_id=200>; rel="prev"`,
			wantMaxID:  "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := parseLinkNextMaxID(tc.linkHeader)
			if got != tc.wantMaxID {
				t.Errorf("parseLinkNextMaxID(%q) = %q, want %q", tc.linkHeader, got, tc.wantMaxID)
			}
		})
	}
}

// parseQueryString は raw query string をキー=値のマップに変換するヘルパー。
func parseQueryString(raw string) (map[string]string, error) {
	result := make(map[string]string)
	if raw == "" {
		return result, nil
	}
	pairs := splitQuery(raw)
	for _, pair := range pairs {
		for i := 0; i < len(pair); i++ {
			if pair[i] == '=' {
				result[pair[:i]] = pair[i+1:]
				break
			}
		}
	}
	return result, nil
}

func splitQuery(raw string) []string {
	var parts []string
	start := 0
	for i := 0; i < len(raw); i++ {
		if raw[i] == '&' {
			parts = append(parts, raw[start:i])
			start = i + 1
		}
	}
	parts = append(parts, raw[start:])
	return parts
}
