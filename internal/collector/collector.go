package collector

import "context"

// Collector はリモートソースからアイテムを収集する。
type Collector interface {
	// Collect はすべての新規アイテムを収集して返す。
	// sinceID が空文字列でない場合、そのID以降のアイテムのみを返す。
	Collect(ctx context.Context, sinceID string) ([]CollectedItem, error)
	// SourceName はアーカイブディレクトリ名として使われる識別子を返す ("mastodon", "zenn/articles" など)。
	SourceName() string
}

// CollectedItem は収集した1件のアイテムを表す。
type CollectedItem struct {
	ID          string // ファイル名のベース (例: "109654321234" や "my-article-slug")
	TextContent string // プレーンテキスト形式
	JSONContent []byte // JSON形式 (jsonv2 でシリアライズ済み)
}
