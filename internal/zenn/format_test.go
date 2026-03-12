package zenn

import (
	"strings"
	"testing"
	"time"

	"github.com/osak/solvion/internal/htmlutil"
)

func mustParseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestFormatArticle(t *testing.T) {
	_ = t.Context() // use t.Context() as required

	a := ArticleDetail{
		Article: Article{
			Slug:        "go-125-new-features",
			Title:       "Go 1.25の新機能まとめ",
			ArticleType: "tech",
			Emoji:       "🚀",
			PublishedAt: mustParseTime("2025-01-15T12:00:00Z"),
			Path:        "/osak/articles/go-125-new-features",
			Topics: []Topic{
				{ID: 1, Name: "golang", DisplayName: "Go"},
				{ID: 2, Name: "programming", DisplayName: "プログラミング"},
			},
		},
		BodyHTML: "<h2>はじめに</h2>\n<p>Go 1.25では多くの改善が加えられました。</p>",
	}

	item, err := FormatArticle(a)
	if err != nil {
		t.Fatalf("FormatArticle: %v", err)
	}

	if item.ID != "go-125-new-features" {
		t.Errorf("unexpected ID: %s", item.ID)
	}

	text := item.TextContent
	wantLines := []string{
		"Title: Go 1.25の新機能まとめ",
		"Date: 2025-01-15T12:00:00Z",
		"Emoji: 🚀",
		"Type: tech",
		"Topics: golang, programming",
		"URL: https://zenn.dev/osak/articles/go-125-new-features",
		"---",
		"はじめに",
		"Go 1.25では多くの改善が加えられました。",
	}
	for _, want := range wantLines {
		if !strings.Contains(text, want) {
			t.Errorf("text content missing %q\ngot:\n%s", want, text)
		}
	}

	// HTML tags should be stripped
	if strings.Contains(text, "<h2>") || strings.Contains(text, "<p>") {
		t.Errorf("HTML tags should be stripped from text content")
	}

	// JSON should be non-empty
	if len(item.JSONContent) == 0 {
		t.Error("expected non-empty JSONContent")
	}
}

func TestFormatArticle_NoTopics(t *testing.T) {
	_ = t.Context()

	a := ArticleDetail{
		Article: Article{
			Slug:        "simple-article",
			Title:       "シンプルな記事",
			ArticleType: "idea",
			Emoji:       "✏️",
			PublishedAt: mustParseTime("2025-02-01T09:00:00Z"),
			Path:        "/osak/articles/simple-article",
			Topics:      []Topic{},
		},
		BodyHTML: "<p>本文です。</p>",
	}

	item, err := FormatArticle(a)
	if err != nil {
		t.Fatalf("FormatArticle: %v", err)
	}
	if item.ID != "simple-article" {
		t.Errorf("unexpected ID: %s", item.ID)
	}
	if !strings.Contains(item.TextContent, "Topics: ") {
		t.Error("expected Topics line")
	}
}

func TestFormatScrap(t *testing.T) {
	_ = t.Context()

	user := User{ID: 99, Username: "osak", Name: "osak"}
	s := ScrapDetail{
		Scrap: Scrap{
			Slug:      "abc123",
			Title:     "Goの学習メモ",
			Closed:    false,
			CreatedAt: mustParseTime("2025-01-10T10:00:00Z"),
			Path:      "/osak/scraps/abc123",
			Topics:    []Topic{{ID: 1, Name: "golang", DisplayName: "Go"}},
			User:      user,
		},
		Comments: []Comment{
			{
				ID:        3001,
				BodyHTML:  "<p>最初のメモ: <code>go mod init</code> でモジュールを初期化する</p>",
				CreatedAt: mustParseTime("2025-01-10T11:00:00Z"),
				User:      user,
			},
			{
				ID:        3002,
				BodyHTML:  "<p>goroutineとchannelについて調べた。</p>",
				CreatedAt: mustParseTime("2025-01-12T15:00:00Z"),
				User:      user,
			},
		},
	}

	item, err := FormatScrap(s)
	if err != nil {
		t.Fatalf("FormatScrap: %v", err)
	}

	if item.ID != "abc123" {
		t.Errorf("unexpected ID: %s", item.ID)
	}

	text := item.TextContent
	wantLines := []string{
		"Title: Goの学習メモ",
		"Created: 2025-01-10T10:00:00Z",
		"Status: open",
		"Topics: golang",
		"URL: https://zenn.dev/osak/scraps/abc123",
		"---",
		"[Comment 1] 2025-01-10T11:00:00Z by osak",
		"[Comment 2] 2025-01-12T15:00:00Z by osak",
		"go mod init",
		"goroutineとchannelについて調べた。",
	}
	for _, want := range wantLines {
		if !strings.Contains(text, want) {
			t.Errorf("text content missing %q\ngot:\n%s", want, text)
		}
	}

	if strings.Contains(text, "<p>") || strings.Contains(text, "<code>") {
		t.Error("HTML tags should be stripped from comment body")
	}

	if len(item.JSONContent) == 0 {
		t.Error("expected non-empty JSONContent")
	}
}

func TestFormatScrap_Closed(t *testing.T) {
	_ = t.Context()

	closedAt := mustParseTime("2025-03-01T00:00:00Z")
	s := ScrapDetail{
		Scrap: Scrap{
			Slug:      "closed-scrap",
			Title:     "クローズ済みスクラップ",
			Closed:    true,
			ClosedAt:  &closedAt,
			CreatedAt: mustParseTime("2025-02-01T10:00:00Z"),
			Path:      "/osak/scraps/closed-scrap",
			Topics:    []Topic{},
			User:      User{ID: 99, Username: "osak"},
		},
		Comments: []Comment{},
	}

	item, err := FormatScrap(s)
	if err != nil {
		t.Fatalf("FormatScrap: %v", err)
	}
	if !strings.Contains(item.TextContent, "Status: closed") {
		t.Errorf("expected 'Status: closed' in text content\ngot:\n%s", item.TextContent)
	}
}

func TestStripHTML(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"<p>Hello</p>", "Hello"},
		{"<h2>Title</h2>", "Title"},
		{"<p>A &amp; B</p>", "A & B"},
		{"no tags here", "no tags here"},
		{"<ul><li>item1</li><li>item2</li></ul>", "item1item2"},
		{"<a href=\"https://example.com\">link</a>", "link"},
	}
	for _, tc := range cases {
		got := htmlutil.StripTags(tc.input)
		if got != tc.want {
			t.Errorf("htmlutil.StripTags(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}
