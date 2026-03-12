package zenn

import (
	"context"
	"log/slog"
	"time"

	"github.com/osak/solvion/internal/collector"
	"github.com/osak/solvion/internal/config"
)

// ArticleCollector は Zenn の記事を収集する。
type ArticleCollector struct {
	Client   *Client
	Username string
	Logger   *slog.Logger
}

// ScrapCollector は Zenn のスクラップを収集する。
type ScrapCollector struct {
	Client   *Client
	Username string
	Logger   *slog.Logger
}

// NewArticleCollector は設定から ArticleCollector を生成する。
func NewArticleCollector(cfg config.ZennConfig, logger *slog.Logger) *ArticleCollector {
	return &ArticleCollector{
		Client:   NewClient(logger),
		Username: cfg.Username,
		Logger:   logger,
	}
}

// NewScrapCollector は設定から ScrapCollector を生成する。
func NewScrapCollector(cfg config.ZennConfig, logger *slog.Logger) *ScrapCollector {
	return &ScrapCollector{
		Client:   NewClient(logger),
		Username: cfg.Username,
		Logger:   logger,
	}
}

// SourceName は "zenn/articles" を返す。
func (c *ArticleCollector) SourceName() string { return "zenn/articles" }

// SourceName は "zenn/scraps" を返す。
func (c *ScrapCollector) SourceName() string { return "zenn/scraps" }

// Collect は全記事を取得し、sinceID (slug) より後のアイテムを返す。
func (c *ArticleCollector) Collect(ctx context.Context, sinceID string) ([]collector.CollectedItem, error) {
	var items []collector.CollectedItem

	for page := 1; ; page++ {
		resp, err := c.Client.GetArticles(ctx, c.Username, page)
		if err != nil {
			return nil, err
		}
		for _, article := range resp.Articles {
			detail, err := c.Client.GetArticleDetail(ctx, article.Slug)
			if err != nil {
				return nil, err
			}
			item, err := FormatArticle(detail.Article)
			if err != nil {
				return nil, err
			}
			items = append(items, item)
			time.Sleep(100 * time.Millisecond)
		}
		if resp.NextPage == nil {
			break
		}
	}

	if sinceID == "" {
		return items, nil
	}
	return filterSinceID(items, sinceID), nil
}

// Collect は全スクラップを取得し、sinceID (slug) より後のアイテムを返す。
func (c *ScrapCollector) Collect(ctx context.Context, sinceID string) ([]collector.CollectedItem, error) {
	var items []collector.CollectedItem

	for page := 1; ; page++ {
		resp, err := c.Client.GetScraps(ctx, c.Username, page)
		if err != nil {
			return nil, err
		}
		for _, scrap := range resp.Scraps {
			detail, err := c.Client.GetScrapDetail(ctx, scrap.Slug)
			if err != nil {
				return nil, err
			}
			item, err := FormatScrap(detail.Scrap)
			if err != nil {
				return nil, err
			}
			items = append(items, item)
			time.Sleep(100 * time.Millisecond)
		}
		if resp.NextPage == nil {
			break
		}
	}

	if sinceID == "" {
		return items, nil
	}
	return filterSinceID(items, sinceID), nil
}

// filterSinceID は items の中で sinceID と一致する slug が見つかった以降の
// アイテムを除いて返す（sinceID のアイテム自体も除外）。
// sinceID が見つからない場合は全件返す。
func filterSinceID(items []collector.CollectedItem, sinceID string) []collector.CollectedItem {
	for i, item := range items {
		if item.ID == sinceID {
			return items[:i]
		}
	}
	return items
}

// インターフェース実装の確認
var _ collector.Collector = (*ArticleCollector)(nil)
var _ collector.Collector = (*ScrapCollector)(nil)
