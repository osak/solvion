package zenn

import (
	jsonv2 "encoding/json/v2"
	"fmt"
	"strings"

	"github.com/osak/solvion/internal/collector"
	"github.com/osak/solvion/internal/htmlutil"
)

// topicNames は Topics スライスから表示名を取り出してカンマ区切りで返す。
func topicNames(topics []Topic) string {
	names := make([]string, len(topics))
	for i, t := range topics {
		names[i] = t.Name
	}
	return strings.Join(names, ", ")
}

// FormatArticle は ArticleDetail を CollectedItem に変換する。
// CollectedItem.ID = article.Slug
func FormatArticle(a ArticleDetail) (collector.CollectedItem, error) {
	var sb strings.Builder
	fmt.Fprintf(&sb, "Title: %s\n", a.Title)
	fmt.Fprintf(&sb, "Date: %s\n", a.PublishedAt.UTC().Format("2006-01-02T15:04:05Z"))
	fmt.Fprintf(&sb, "Emoji: %s\n", a.Emoji)
	fmt.Fprintf(&sb, "Type: %s\n", a.ArticleType)
	fmt.Fprintf(&sb, "Topics: %s\n", topicNames(a.Topics))
	fmt.Fprintf(&sb, "URL: https://zenn.dev%s\n", a.Path)
	sb.WriteString("\n---\n\n")
	sb.WriteString(htmlutil.StripTags(a.BodyHTML))

	jsonBytes, err := jsonv2.Marshal(a)
	if err != nil {
		return collector.CollectedItem{}, fmt.Errorf("marshaling article %s: %w", a.Slug, err)
	}

	return collector.CollectedItem{
		ID:          a.Slug,
		TextContent: sb.String(),
		JSONContent: jsonBytes,
	}, nil
}

// FormatScrap は ScrapDetail を CollectedItem に変換する。
// CollectedItem.ID = scrap.Slug
func FormatScrap(s ScrapDetail) (collector.CollectedItem, error) {
	var sb strings.Builder
	fmt.Fprintf(&sb, "Title: %s\n", s.Title)
	fmt.Fprintf(&sb, "Created: %s\n", s.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"))

	status := "open"
	if s.Closed {
		status = "closed"
	}
	fmt.Fprintf(&sb, "Status: %s\n", status)
	fmt.Fprintf(&sb, "Topics: %s\n", topicNames(s.Topics))
	fmt.Fprintf(&sb, "URL: https://zenn.dev%s\n", s.Path)
	sb.WriteString("\n---\n\n")

	for i, c := range s.Comments {
		fmt.Fprintf(&sb, "[Comment %d] %s by %s\n", i+1, c.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"), c.User.Username)
		sb.WriteString(htmlutil.StripTags(c.BodyHTML))
		sb.WriteString("\n\n")
	}

	jsonBytes, err := jsonv2.Marshal(s)
	if err != nil {
		return collector.CollectedItem{}, fmt.Errorf("marshaling scrap %s: %w", s.Slug, err)
	}

	return collector.CollectedItem{
		ID:          s.Slug,
		TextContent: sb.String(),
		JSONContent: jsonBytes,
	}, nil
}
