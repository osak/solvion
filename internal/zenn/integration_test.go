package zenn

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/osak/solvion/internal/archive"
)

func TestIntegration_ZennArticleCollector(t *testing.T) {
	mux := http.NewServeMux()

	// 記事一覧エンドポイント
	mux.HandleFunc("/api/articles", func(w http.ResponseWriter, r *http.Request) {
		data, err := os.ReadFile("../../testdata/zenn/articles_page1.json")
		if err != nil {
			t.Errorf("reading fixture: %v", err)
			http.Error(w, "fixture error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
	})

	// 記事詳細エンドポイント（スラッグによるルーティング）
	mux.HandleFunc("/api/articles/", func(w http.ResponseWriter, r *http.Request) {
		data, err := os.ReadFile("../../testdata/zenn/article_detail.json")
		if err != nil {
			t.Errorf("reading fixture: %v", err)
			http.Error(w, "fixture error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	client := &Client{
		BaseURL:    srv.URL,
		HTTPClient: srv.Client(),
		Logger:     logger,
	}

	col := &ArticleCollector{
		Client:   client,
		Username: "testuser",
		Logger:   logger,
	}

	ctx := t.Context()
	items, err := col.Collect(ctx, "")
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].ID != "go-125-new-features" {
		t.Errorf("unexpected item ID: %s", items[0].ID)
	}
	if items[0].TextContent == "" {
		t.Error("expected non-empty TextContent")
	}
	if len(items[0].JSONContent) == 0 {
		t.Error("expected non-empty JSONContent")
	}

	// TextContentに期待されるフィールドが含まれていることを確認
	if !strings.Contains(items[0].TextContent, "Go 1.25の新機能まとめ") {
		t.Error("TextContent should contain article title")
	}

	// archive.Writer でファイルに書き出す
	tmpDir := t.TempDir()
	w := archive.NewWriter(tmpDir, logger)
	for _, item := range items {
		if err := w.Write(col.SourceName(), item); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}

	// zenn/articles/ ディレクトリに .txt と .json ファイルが生成されることを確認
	articleDir := filepath.Join(tmpDir, "zenn", "articles")
	entries, err := os.ReadDir(articleDir)
	if err != nil {
		t.Fatalf("reading output dir %s: %v", articleDir, err)
	}

	var txtFiles, jsonFiles []string
	for _, e := range entries {
		name := e.Name()
		if strings.HasSuffix(name, ".txt") {
			txtFiles = append(txtFiles, name)
		} else if strings.HasSuffix(name, ".json") {
			jsonFiles = append(jsonFiles, name)
		}
	}

	if len(txtFiles) != 1 {
		t.Errorf("expected 1 .txt file, got %d: %v", len(txtFiles), txtFiles)
	}
	if len(jsonFiles) != 1 {
		t.Errorf("expected 1 .json file, got %d: %v", len(jsonFiles), jsonFiles)
	}

	// ファイル名がslugであることを確認
	expectedTxt := "go-125-new-features.txt"
	expectedJSON := "go-125-new-features.json"
	if len(txtFiles) > 0 && txtFiles[0] != expectedTxt {
		t.Errorf("expected txt file %s, got %s", expectedTxt, txtFiles[0])
	}
	if len(jsonFiles) > 0 && jsonFiles[0] != expectedJSON {
		t.Errorf("expected json file %s, got %s", expectedJSON, jsonFiles[0])
	}

	// テキストファイルの内容を確認
	if len(txtFiles) > 0 {
		txtPath := filepath.Join(articleDir, txtFiles[0])
		content, err := os.ReadFile(txtPath)
		if err != nil {
			t.Fatalf("reading txt file: %v", err)
		}
		if !strings.Contains(string(content), "Title: Go 1.25の新機能まとめ") {
			t.Error("txt file should contain article title header")
		}
	}
}

func TestIntegration_ZennScrapCollector(t *testing.T) {
	mux := http.NewServeMux()

	// スクラップ一覧エンドポイント
	mux.HandleFunc("/api/scraps", func(w http.ResponseWriter, r *http.Request) {
		data, err := os.ReadFile("../../testdata/zenn/scraps_page1.json")
		if err != nil {
			t.Errorf("reading fixture: %v", err)
			http.Error(w, "fixture error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
	})

	// スクラップ詳細エンドポイント
	mux.HandleFunc("/api/scraps/", func(w http.ResponseWriter, r *http.Request) {
		data, err := os.ReadFile("../../testdata/zenn/scrap_detail.json")
		if err != nil {
			t.Errorf("reading fixture: %v", err)
			http.Error(w, "fixture error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	client := &Client{
		BaseURL:    srv.URL,
		HTTPClient: srv.Client(),
		Logger:     logger,
	}

	col := &ScrapCollector{
		Client:   client,
		Username: "testuser",
		Logger:   logger,
	}

	ctx := t.Context()
	items, err := col.Collect(ctx, "")
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].ID != "abc123" {
		t.Errorf("unexpected item ID: %s", items[0].ID)
	}
	if items[0].TextContent == "" {
		t.Error("expected non-empty TextContent")
	}
	if len(items[0].JSONContent) == 0 {
		t.Error("expected non-empty JSONContent")
	}

	// スクラップのコメントがテキスト形式に含まれることを確認
	if !strings.Contains(items[0].TextContent, "[Comment 1]") {
		t.Error("TextContent should contain scrap comments")
	}
	if !strings.Contains(items[0].TextContent, "[Comment 2]") {
		t.Error("TextContent should contain second comment")
	}
	// コメント本文がHTMLストリップされて含まれることを確認
	if !strings.Contains(items[0].TextContent, "go mod init") {
		t.Error("TextContent should contain stripped HTML comment body")
	}

	// archive.Writer でファイルに書き出す
	tmpDir := t.TempDir()
	w := archive.NewWriter(tmpDir, logger)
	for _, item := range items {
		if err := w.Write(col.SourceName(), item); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}

	// zenn/scraps/ ディレクトリに .txt と .json ファイルが生成されることを確認
	scrapDir := filepath.Join(tmpDir, "zenn", "scraps")
	entries, err := os.ReadDir(scrapDir)
	if err != nil {
		t.Fatalf("reading output dir %s: %v", scrapDir, err)
	}

	var txtFiles, jsonFiles []string
	for _, e := range entries {
		name := e.Name()
		if strings.HasSuffix(name, ".txt") {
			txtFiles = append(txtFiles, name)
		} else if strings.HasSuffix(name, ".json") {
			jsonFiles = append(jsonFiles, name)
		}
	}

	if len(txtFiles) != 1 {
		t.Errorf("expected 1 .txt file, got %d: %v", len(txtFiles), txtFiles)
	}
	if len(jsonFiles) != 1 {
		t.Errorf("expected 1 .json file, got %d: %v", len(jsonFiles), jsonFiles)
	}

	// ファイル名がslugであることを確認
	expectedTxt := "abc123.txt"
	expectedJSON := "abc123.json"
	if len(txtFiles) > 0 && txtFiles[0] != expectedTxt {
		t.Errorf("expected txt file %s, got %s", expectedTxt, txtFiles[0])
	}
	if len(jsonFiles) > 0 && jsonFiles[0] != expectedJSON {
		t.Errorf("expected json file %s, got %s", expectedJSON, jsonFiles[0])
	}

	// テキストファイルの内容を確認（コメントが含まれる）
	if len(txtFiles) > 0 {
		txtPath := filepath.Join(scrapDir, txtFiles[0])
		content, err := os.ReadFile(txtPath)
		if err != nil {
			t.Fatalf("reading txt file: %v", err)
		}
		contentStr := string(content)
		if !strings.Contains(contentStr, "Title: Goの学習メモ") {
			t.Error("txt file should contain scrap title header")
		}
		if !strings.Contains(contentStr, "[Comment 1]") {
			t.Error("txt file should contain comments")
		}
	}
}

func TestIntegration_ZennArticleCollector_Pagination(t *testing.T) {
	// 1ページ目: next_page: 2 を含む
	page1JSON := `{
		"articles": [
			{
				"id": 2001,
				"slug": "page1-article",
				"title": "1ページ目の記事",
				"post_type": "Article",
				"article_type": "tech",
				"emoji": "📝",
				"body_letters_count": 100,
				"comments_count": 0,
				"liked_count": 1,
				"bookmarked_count": 0,
				"published_at": "2025-01-01T00:00:00Z",
				"body_updated_at": "2025-01-01T00:00:00Z",
				"path": "/testuser/articles/page1-article",
				"user": {"id": 1, "username": "testuser", "name": "testuser", "avatar_small_url": ""},
				"topics": []
			}
		],
		"next_page": 2
	}`

	// 2ページ目: next_page: null を含む
	page2JSON := `{
		"articles": [
			{
				"id": 2002,
				"slug": "page2-article",
				"title": "2ページ目の記事",
				"post_type": "Article",
				"article_type": "idea",
				"emoji": "💡",
				"body_letters_count": 50,
				"comments_count": 0,
				"liked_count": 2,
				"bookmarked_count": 0,
				"published_at": "2025-02-01T00:00:00Z",
				"body_updated_at": "2025-02-01T00:00:00Z",
				"path": "/testuser/articles/page2-article",
				"user": {"id": 1, "username": "testuser", "name": "testuser", "avatar_small_url": ""},
				"topics": []
			}
		],
		"next_page": null
	}`

	// 記事詳細テンプレート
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
			"path": "/testuser/articles/%s",
			"user": {"id": 1, "username": "testuser", "name": "testuser", "avatar_small_url": ""},
			"topics": [],
			"body_html": "<p>本文</p>"
		}
	}`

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
		case "page1-article":
			id, title = 2001, "1ページ目の記事"
		case "page2-article":
			id, title = 2002, "2ページ目の記事"
		default:
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, detailTemplate, id, slug, title, slug)
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	client := &Client{
		BaseURL:    srv.URL,
		HTTPClient: srv.Client(),
		Logger:     logger,
	}

	col := &ArticleCollector{
		Client:   client,
		Username: "testuser",
		Logger:   logger,
	}

	ctx := t.Context()
	items, err := col.Collect(ctx, "")
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}

	// 合計2件が取得されることを確認
	if len(items) != 2 {
		t.Fatalf("expected 2 items from 2 pages, got %d", len(items))
	}

	// ページリクエスト数の確認
	if pageCount != 2 {
		t.Errorf("expected 2 page requests, got %d", pageCount)
	}

	// 各ページのアイテムが含まれることを確認
	slugs := make(map[string]bool)
	for _, item := range items {
		slugs[item.ID] = true
	}
	if !slugs["page1-article"] {
		t.Error("expected page1-article in items")
	}
	if !slugs["page2-article"] {
		t.Error("expected page2-article in items")
	}

	// archive.Writer でファイルに書き出す（フルパスのテスト）
	tmpDir := t.TempDir()
	w := archive.NewWriter(tmpDir, logger)
	for _, item := range items {
		if err := w.Write(col.SourceName(), item); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}

	// 2件分のファイルが生成されることを確認
	articleDir := filepath.Join(tmpDir, "zenn", "articles")
	entries, err := os.ReadDir(articleDir)
	if err != nil {
		t.Fatalf("reading output dir %s: %v", articleDir, err)
	}

	var txtCount, jsonCount int
	for _, e := range entries {
		name := e.Name()
		if strings.HasSuffix(name, ".txt") {
			txtCount++
		} else if strings.HasSuffix(name, ".json") {
			jsonCount++
		}
	}

	if txtCount != 2 {
		t.Errorf("expected 2 .txt files, got %d", txtCount)
	}
	if jsonCount != 2 {
		t.Errorf("expected 2 .json files, got %d", jsonCount)
	}
}
