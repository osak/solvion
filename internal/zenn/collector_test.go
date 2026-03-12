package zenn

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/osak/solvion/internal/collector"
)

// mockZennServer は Zenn API をモックするテストサーバーを提供する。
type mockZennServer struct {
	articlesPages  []string // JSON fixture paths per page (1-indexed → index 0 = page 1)
	articleDetails map[string]string
	scrapsPages    []string
	scrapDetails   map[string]string
}

func (m *mockZennServer) newServer(t *testing.T) *Client {
	t.Helper()
	mux := http.NewServeMux()

	mux.HandleFunc("/api/articles", func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		idx := 0
		fmt.Sscanf(page, "%d", &idx)
		idx-- // 1-indexed → 0-indexed
		if idx < 0 || idx >= len(m.articlesPages) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		serveFile(t, w, m.articlesPages[idx])
	})

	mux.HandleFunc("/api/articles/", func(w http.ResponseWriter, r *http.Request) {
		slug := r.URL.Path[len("/api/articles/"):]
		path, ok := m.articleDetails[slug]
		if !ok {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		serveFile(t, w, path)
	})

	mux.HandleFunc("/api/scraps", func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		idx := 0
		fmt.Sscanf(page, "%d", &idx)
		idx--
		if idx < 0 || idx >= len(m.scrapsPages) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		serveFile(t, w, m.scrapsPages[idx])
	})

	mux.HandleFunc("/api/scraps/", func(w http.ResponseWriter, r *http.Request) {
		slug := r.URL.Path[len("/api/scraps/"):]
		path, ok := m.scrapDetails[slug]
		if !ok {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		serveFile(t, w, path)
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return &Client{
		BaseURL:    srv.URL,
		HTTPClient: srv.Client(),
		Logger:     slog.New(slog.NewTextHandler(os.Stderr, nil)),
	}
}

func serveFile(t *testing.T, w http.ResponseWriter, path string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Errorf("reading fixture %s: %v", path, err)
		http.Error(w, "fixture error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

func TestArticleCollector_Collect_SinglePage(t *testing.T) {
	mock := &mockZennServer{
		articlesPages: []string{"../../testdata/zenn/articles_page1.json"},
		articleDetails: map[string]string{
			"go-125-new-features": "../../testdata/zenn/article_detail.json",
		},
	}
	client := mock.newServer(t)

	c := &ArticleCollector{
		Client:   client,
		Username: "osak",
		Logger:   slog.New(slog.NewTextHandler(os.Stderr, nil)),
	}

	items, err := c.Collect(t.Context(), "")
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].ID != "go-125-new-features" {
		t.Errorf("unexpected ID: %s", items[0].ID)
	}
}

func TestArticleCollector_Collect_Pagination(t *testing.T) {
	// page1 の next_page = 2 を返すフィクスチャを動的に生成する
	page1JSON := `{
		"articles": [
			{
				"id": 1001,
				"slug": "article-old",
				"title": "古い記事",
				"post_type": "Article",
				"article_type": "tech",
				"emoji": "📝",
				"body_letters_count": 100,
				"comments_count": 0,
				"liked_count": 1,
				"bookmarked_count": 0,
				"published_at": "2025-01-01T00:00:00Z",
				"body_updated_at": "2025-01-01T00:00:00Z",
				"path": "/osak/articles/article-old",
				"user": {"id": 99, "username": "osak", "name": "osak", "avatar_small_url": ""},
				"topics": []
			}
		],
		"next_page": 2
	}`
	page2JSON := `{
		"articles": [
			{
				"id": 1002,
				"slug": "article-new",
				"title": "新しい記事",
				"post_type": "Article",
				"article_type": "idea",
				"emoji": "💡",
				"body_letters_count": 50,
				"comments_count": 0,
				"liked_count": 2,
				"bookmarked_count": 0,
				"published_at": "2025-02-01T00:00:00Z",
				"body_updated_at": "2025-02-01T00:00:00Z",
				"path": "/osak/articles/article-new",
				"user": {"id": 99, "username": "osak", "name": "osak", "avatar_small_url": ""},
				"topics": []
			}
		],
		"next_page": null
	}`
	detailTemplate := `{
		"article": {
			"id": %d,
			"slug": %q,
			"title": %q,
			"post_type": "Article",
			"article_type": "tech",
			"emoji": "📝",
			"body_letters_count": 100,
			"comments_count": 0,
			"liked_count": 1,
			"bookmarked_count": 0,
			"published_at": "2025-01-01T00:00:00Z",
			"body_updated_at": "2025-01-01T00:00:00Z",
			"path": "/osak/articles/%s",
			"user": {"id": 99, "username": "osak", "name": "osak", "avatar_small_url": ""},
			"topics": [],
			"body_html": "<p>本文</p>"
		}
	}`

	// ページ別カウンター
	pageCount := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/api/articles", func(w http.ResponseWriter, r *http.Request) {
		pageCount++
		w.Header().Set("Content-Type", "application/json")
		if pageCount == 1 {
			w.Write([]byte(page1JSON))
		} else {
			w.Write([]byte(page2JSON))
		}
	})
	mux.HandleFunc("/api/articles/", func(w http.ResponseWriter, r *http.Request) {
		slug := r.URL.Path[len("/api/articles/"):]
		var id int
		var title string
		switch slug {
		case "article-old":
			id, title = 1001, "古い記事"
		case "article-new":
			id, title = 1002, "新しい記事"
		default:
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, detailTemplate, id, slug, title, slug)
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	client := &Client{
		BaseURL:    srv.URL,
		HTTPClient: srv.Client(),
		Logger:     slog.New(slog.NewTextHandler(os.Stderr, nil)),
	}

	c := &ArticleCollector{
		Client:   client,
		Username: "osak",
		Logger:   slog.New(slog.NewTextHandler(os.Stderr, nil)),
	}

	items, err := c.Collect(t.Context(), "")
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items from 2 pages, got %d", len(items))
	}
	if pageCount != 2 {
		t.Errorf("expected 2 page requests, got %d", pageCount)
	}
}

func TestArticleCollector_Collect_SinceID(t *testing.T) {
	mock := &mockZennServer{
		articlesPages: []string{"../../testdata/zenn/articles_page1.json"},
		articleDetails: map[string]string{
			"go-125-new-features": "../../testdata/zenn/article_detail.json",
		},
	}
	client := mock.newServer(t)

	c := &ArticleCollector{
		Client:   client,
		Username: "osak",
		Logger:   slog.New(slog.NewTextHandler(os.Stderr, nil)),
	}

	// sinceID に唯一の記事のスラッグを渡すと空スライスが返る
	items, err := c.Collect(t.Context(), "go-125-new-features")
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}
	if len(items) != 0 {
		t.Errorf("expected 0 items when sinceID matches, got %d", len(items))
	}
}

func TestArticleCollector_Collect_SinceID_NotFound(t *testing.T) {
	mock := &mockZennServer{
		articlesPages: []string{"../../testdata/zenn/articles_page1.json"},
		articleDetails: map[string]string{
			"go-125-new-features": "../../testdata/zenn/article_detail.json",
		},
	}
	client := mock.newServer(t)

	c := &ArticleCollector{
		Client:   client,
		Username: "osak",
		Logger:   slog.New(slog.NewTextHandler(os.Stderr, nil)),
	}

	// sinceID が存在しない場合は全件返す
	items, err := c.Collect(t.Context(), "nonexistent-slug")
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}
	if len(items) != 1 {
		t.Errorf("expected 1 item when sinceID not found, got %d", len(items))
	}
}

func TestScrapCollector_Collect_SinglePage(t *testing.T) {
	mock := &mockZennServer{
		scrapsPages: []string{"../../testdata/zenn/scraps_page1.json"},
		scrapDetails: map[string]string{
			"abc123": "../../testdata/zenn/scrap_detail.json",
		},
	}
	client := mock.newServer(t)

	c := &ScrapCollector{
		Client:   client,
		Username: "osak",
		Logger:   slog.New(slog.NewTextHandler(os.Stderr, nil)),
	}

	items, err := c.Collect(t.Context(), "")
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].ID != "abc123" {
		t.Errorf("unexpected ID: %s", items[0].ID)
	}
}

func TestScrapCollector_Collect_SinceID(t *testing.T) {
	mock := &mockZennServer{
		scrapsPages: []string{"../../testdata/zenn/scraps_page1.json"},
		scrapDetails: map[string]string{
			"abc123": "../../testdata/zenn/scrap_detail.json",
		},
	}
	client := mock.newServer(t)

	c := &ScrapCollector{
		Client:   client,
		Username: "osak",
		Logger:   slog.New(slog.NewTextHandler(os.Stderr, nil)),
	}

	items, err := c.Collect(t.Context(), "abc123")
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}
	if len(items) != 0 {
		t.Errorf("expected 0 items when sinceID matches, got %d", len(items))
	}
}

func TestCollectorSourceNames(t *testing.T) {
	ac := &ArticleCollector{}
	sc := &ScrapCollector{}

	if ac.SourceName() != "zenn/articles" {
		t.Errorf("ArticleCollector.SourceName() = %q, want %q", ac.SourceName(), "zenn/articles")
	}
	if sc.SourceName() != "zenn/scraps" {
		t.Errorf("ScrapCollector.SourceName() = %q, want %q", sc.SourceName(), "zenn/scraps")
	}
}

// インターフェース準拠の確認
func TestCollectorInterfaceCompliance(t *testing.T) {
	var _ collector.Collector = (*ArticleCollector)(nil)
	var _ collector.Collector = (*ScrapCollector)(nil)
}

// filterSinceID のユニットテスト
func TestFilterSinceID(t *testing.T) {
	items := []collector.CollectedItem{
		{ID: "a"},
		{ID: "b"},
		{ID: "c"},
		{ID: "d"},
	}

	t.Run("match in middle", func(t *testing.T) {
		got := filterSinceID(items, "b")
		if len(got) != 1 || got[0].ID != "a" {
			t.Errorf("expected [a], got %v", got)
		}
	})

	t.Run("match at start", func(t *testing.T) {
		got := filterSinceID(items, "a")
		if len(got) != 0 {
			t.Errorf("expected empty, got %v", got)
		}
	})

	t.Run("match at end", func(t *testing.T) {
		got := filterSinceID(items, "d")
		if len(got) != 3 {
			t.Errorf("expected 3 items, got %v", got)
		}
	})

	t.Run("no match returns all", func(t *testing.T) {
		got := filterSinceID(items, "z")
		if len(got) != 4 {
			t.Errorf("expected 4 items, got %v", got)
		}
	})

	t.Run("empty sinceID handled by caller", func(t *testing.T) {
		// filterSinceID is only called when sinceID != ""
		// but test it anyway: empty string won't match any real slug
		got := filterSinceID(items, "")
		if len(got) != 4 {
			t.Errorf("expected 4 items, got %v", got)
		}
	})
}

// cancelledContext のテスト
func TestArticleCollector_Collect_ContextCancelled(t *testing.T) {
	mock := &mockZennServer{
		articlesPages: []string{"../../testdata/zenn/articles_page1.json"},
		articleDetails: map[string]string{
			"go-125-new-features": "../../testdata/zenn/article_detail.json",
		},
	}
	client := mock.newServer(t)

	c := &ArticleCollector{
		Client:   client,
		Username: "osak",
		Logger:   slog.New(slog.NewTextHandler(os.Stderr, nil)),
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel() // キャンセル済みコンテキスト

	_, err := c.Collect(ctx, "")
	if err == nil {
		t.Error("expected error with cancelled context")
	}
}
