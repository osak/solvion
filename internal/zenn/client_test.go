package zenn

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func newTestClient(t *testing.T, mux *http.ServeMux) *Client {
	t.Helper()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return &Client{
		BaseURL:    srv.URL,
		HTTPClient: srv.Client(),
		Logger:     slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug})),
	}
}

func serveFixture(t *testing.T, mux *http.ServeMux, path, fixturePath string) {
	t.Helper()
	data, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatalf("reading fixture %s: %v", fixturePath, err)
	}
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
	})
}

func TestGetArticles(t *testing.T) {
	mux := http.NewServeMux()
	serveFixture(t, mux, "/api/articles", "../../testdata/zenn/articles_page1.json")

	client := newTestClient(t, mux)
	resp, err := client.GetArticles(t.Context(), "osak", 1)
	if err != nil {
		t.Fatalf("GetArticles: %v", err)
	}

	if len(resp.Articles) != 1 {
		t.Fatalf("expected 1 article, got %d", len(resp.Articles))
	}
	a := resp.Articles[0]
	if a.Slug != "go-125-new-features" {
		t.Errorf("unexpected slug: %s", a.Slug)
	}
	if a.Title != "Go 1.25の新機能まとめ" {
		t.Errorf("unexpected title: %s", a.Title)
	}
	if resp.NextPage != nil {
		t.Errorf("expected nil next_page, got %v", resp.NextPage)
	}
}

func TestGetArticleDetail(t *testing.T) {
	mux := http.NewServeMux()
	serveFixture(t, mux, "/api/articles/go-125-new-features", "../../testdata/zenn/article_detail.json")

	client := newTestClient(t, mux)
	resp, err := client.GetArticleDetail(t.Context(), "go-125-new-features")
	if err != nil {
		t.Fatalf("GetArticleDetail: %v", err)
	}

	a := resp.Article
	if a.Slug != "go-125-new-features" {
		t.Errorf("unexpected slug: %s", a.Slug)
	}
	if a.BodyHTML == "" {
		t.Error("expected non-empty body_html")
	}
	if len(a.Topics) != 1 {
		t.Errorf("expected 1 topic, got %d", len(a.Topics))
	}
}

func TestGetScraps(t *testing.T) {
	mux := http.NewServeMux()
	serveFixture(t, mux, "/api/scraps", "../../testdata/zenn/scraps_page1.json")

	client := newTestClient(t, mux)
	resp, err := client.GetScraps(t.Context(), "osak", 1)
	if err != nil {
		t.Fatalf("GetScraps: %v", err)
	}

	if len(resp.Scraps) != 1 {
		t.Fatalf("expected 1 scrap, got %d", len(resp.Scraps))
	}
	s := resp.Scraps[0]
	if s.Slug != "abc123" {
		t.Errorf("unexpected slug: %s", s.Slug)
	}
	if resp.NextPage != nil {
		t.Errorf("expected nil next_page, got %v", resp.NextPage)
	}
}

func TestGetScrapDetail(t *testing.T) {
	mux := http.NewServeMux()
	serveFixture(t, mux, "/api/scraps/abc123", "../../testdata/zenn/scrap_detail.json")

	client := newTestClient(t, mux)
	resp, err := client.GetScrapDetail(t.Context(), "abc123")
	if err != nil {
		t.Fatalf("GetScrapDetail: %v", err)
	}

	s := resp.Scrap
	if s.Slug != "abc123" {
		t.Errorf("unexpected slug: %s", s.Slug)
	}
	if len(s.Comments) != 2 {
		t.Errorf("expected 2 comments, got %d", len(s.Comments))
	}
	if s.Comments[0].BodyHTML == "" {
		t.Error("expected non-empty body_html for first comment")
	}
}

func TestClientUserAgent(t *testing.T) {
	var gotUA string
	mux := http.NewServeMux()
	data, err := os.ReadFile("../../testdata/zenn/articles_page1.json")
	if err != nil {
		t.Fatalf("reading fixture: %v", err)
	}
	mux.HandleFunc("/api/articles", func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
	})

	client := newTestClient(t, mux)
	_, err = client.GetArticles(t.Context(), "osak", 1)
	if err != nil {
		t.Fatalf("GetArticles: %v", err)
	}
	if gotUA != "solvion/1.0" {
		t.Errorf("expected User-Agent 'solvion/1.0', got %q", gotUA)
	}
}
