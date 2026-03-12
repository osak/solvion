package mastodon

import (
	"fmt"
	"strings"

	jsonv2 "encoding/json/v2"

	"github.com/osak/solvion/internal/collector"
	"github.com/osak/solvion/internal/htmlutil"
)

// FormatStatus は Status を CollectedItem に変換する。
func FormatStatus(s Status) (collector.CollectedItem, error) {
	text := formatText(s)

	jsonBytes, err := jsonv2.Marshal(s)
	if err != nil {
		return collector.CollectedItem{}, fmt.Errorf("marshaling status %s: %w", s.ID, err)
	}

	return collector.CollectedItem{
		ID:          s.ID,
		TextContent: text,
		JSONContent: jsonBytes,
	}, nil
}

func formatText(s Status) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("ID: %s\n", s.ID))
	sb.WriteString(fmt.Sprintf("Date: %s\n", s.CreatedAt.UTC().Format("2006-01-02T15:04:05Z")))

	urlStr := s.URI
	if s.URL != nil {
		urlStr = *s.URL
	}
	sb.WriteString(fmt.Sprintf("URL: %s\n", urlStr))
	sb.WriteString(fmt.Sprintf("Visibility: %s\n", s.Visibility))
	sb.WriteString("\n---\n\n")

	body := htmlutil.StripTags(s.Content)
	sb.WriteString(body)

	if len(s.MediaAttachments) > 0 {
		sb.WriteString("\n\n[Attachments]\n")
		for _, att := range s.MediaAttachments {
			if att.Description != nil && *att.Description != "" {
				sb.WriteString(fmt.Sprintf("- %s: %s (alt: %s)\n", att.Type, att.URL, *att.Description))
			} else {
				sb.WriteString(fmt.Sprintf("- %s: %s\n", att.Type, att.URL))
			}
		}
	}

	return sb.String()
}
