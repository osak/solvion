package mastodon

import (
	"strings"
	"testing"
	"time"
)

func TestFormatStatus_ParagraphConversion(t *testing.T) {
	_ = t.Context()

	urlStr := "https://example.social/@user/109654321234567890"
	s := Status{
		ID:         "109654321234567890",
		CreatedAt:  time.Date(2023, 1, 15, 12, 0, 0, 0, time.UTC),
		Visibility: "public",
		URI:        urlStr,
		URL:        &urlStr,
		Content:    `<p>First paragraph</p><p>Second paragraph</p>`,
		Account: Account{
			ID:       "1",
			Username: "user",
			Acct:     "user@example.social",
			URL:      "https://example.social/@user",
		},
		MediaAttachments: []MediaAttachment{},
		Mentions:         []Mention{},
		Tags:             []Tag{},
	}

	item, err := FormatStatus(s)
	if err != nil {
		t.Fatalf("FormatStatus() error = %v", err)
	}

	if !strings.Contains(item.TextContent, "First paragraph\n\nSecond paragraph") {
		t.Errorf("TextContent does not contain expected paragraph conversion, got:\n%s", item.TextContent)
	}
}

func TestFormatStatus_BrConversion(t *testing.T) {
	_ = t.Context()

	urlStr := "https://example.social/@user/109654321234567891"
	s := Status{
		ID:         "109654321234567891",
		CreatedAt:  time.Date(2023, 1, 15, 13, 0, 0, 0, time.UTC),
		Visibility: "public",
		URI:        urlStr,
		URL:        &urlStr,
		Content:    `<p>Line one<br />Line two</p>`,
		Account: Account{
			ID:       "1",
			Username: "user",
			Acct:     "user@example.social",
			URL:      "https://example.social/@user",
		},
		MediaAttachments: []MediaAttachment{},
		Mentions:         []Mention{},
		Tags:             []Tag{},
	}

	item, err := FormatStatus(s)
	if err != nil {
		t.Fatalf("FormatStatus() error = %v", err)
	}

	if !strings.Contains(item.TextContent, "Line one\nLine two") {
		t.Errorf("TextContent does not contain expected br conversion, got:\n%s", item.TextContent)
	}
}

func TestFormatStatus_IDAndMetadata(t *testing.T) {
	_ = t.Context()

	urlStr := "https://example.social/@user/109654321234567892"
	s := Status{
		ID:         "109654321234567892",
		CreatedAt:  time.Date(2023, 1, 15, 12, 0, 0, 0, time.UTC),
		Visibility: "unlisted",
		URI:        urlStr,
		URL:        &urlStr,
		Content:    `<p>Hello</p>`,
		Account: Account{
			ID:       "1",
			Username: "user",
			Acct:     "user@example.social",
			URL:      "https://example.social/@user",
		},
		MediaAttachments: []MediaAttachment{},
		Mentions:         []Mention{},
		Tags:             []Tag{},
	}

	item, err := FormatStatus(s)
	if err != nil {
		t.Fatalf("FormatStatus() error = %v", err)
	}

	if item.ID != "109654321234567892" {
		t.Errorf("item.ID = %q, want %q", item.ID, "109654321234567892")
	}
	if !strings.Contains(item.TextContent, "ID: 109654321234567892") {
		t.Errorf("TextContent missing ID line, got:\n%s", item.TextContent)
	}
	if !strings.Contains(item.TextContent, "Visibility: unlisted") {
		t.Errorf("TextContent missing Visibility line, got:\n%s", item.TextContent)
	}
	if !strings.Contains(item.TextContent, "Date: 2023-01-15T12:00:00Z") {
		t.Errorf("TextContent missing Date line, got:\n%s", item.TextContent)
	}
	if len(item.JSONContent) == 0 {
		t.Error("JSONContent is empty")
	}
}

func TestFormatStatus_Attachments(t *testing.T) {
	_ = t.Context()

	urlStr := "https://example.social/@user/109654321234567893"
	desc := "A beautiful photo"
	s := Status{
		ID:         "109654321234567893",
		CreatedAt:  time.Date(2023, 1, 15, 12, 0, 0, 0, time.UTC),
		Visibility: "public",
		URI:        urlStr,
		URL:        &urlStr,
		Content:    `<p>Check this out</p>`,
		Account: Account{
			ID:       "1",
			Username: "user",
			Acct:     "user@example.social",
			URL:      "https://example.social/@user",
		},
		MediaAttachments: []MediaAttachment{
			{
				ID:          "111",
				Type:        "image",
				URL:         "https://files.example.social/media/photo.jpg",
				PreviewURL:  "https://files.example.social/media/photo_thumb.jpg",
				Description: &desc,
			},
		},
		Mentions: []Mention{},
		Tags:     []Tag{},
	}

	item, err := FormatStatus(s)
	if err != nil {
		t.Fatalf("FormatStatus() error = %v", err)
	}

	if !strings.Contains(item.TextContent, "[Attachments]") {
		t.Errorf("TextContent missing [Attachments] section, got:\n%s", item.TextContent)
	}
	if !strings.Contains(item.TextContent, "A beautiful photo") {
		t.Errorf("TextContent missing attachment description, got:\n%s", item.TextContent)
	}
}
