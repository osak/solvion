package htmlutil

import (
	"html"
	"regexp"
	"strings"
)

var (
	reParagraph = regexp.MustCompile(`(?i)<p[^>]*>(.*?)</p>`)
	reBr        = regexp.MustCompile(`(?i)<br\s*/?>`)
	reTag       = regexp.MustCompile(`<[^>]+>`)
)

// StripTags は HTML から全タグを除去し、<p> を \n\n に、<br> を \n に変換する。
func StripTags(htmlStr string) string {
	// <p>...</p> → ...\n\n
	result := reParagraph.ReplaceAllStringFunc(htmlStr, func(match string) string {
		inner := reParagraph.FindStringSubmatch(match)
		if len(inner) < 2 {
			return match
		}
		return inner[1] + "\n\n"
	})

	// <br> or <br /> → \n
	result = reBr.ReplaceAllString(result, "\n")

	// その他タグ → 除去
	result = reTag.ReplaceAllString(result, "")

	// HTML エンティティのアンエスケープ
	result = html.UnescapeString(result)

	return strings.TrimSpace(result)
}

// UnescapeEntities は HTML エンティティをアンエスケープする。
func UnescapeEntities(s string) string {
	return html.UnescapeString(s)
}
