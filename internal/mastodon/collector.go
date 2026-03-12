package mastodon

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/osak/solvion/internal/collector"
	"github.com/osak/solvion/internal/config"
)

// MastodonCollector は Mastodon から投稿を収集する collector.Collector 実装。
type MastodonCollector struct {
	Client    *Client
	AccountID string
	Logger    *slog.Logger
}

// NewMastodonCollector は MastodonConfig から MastodonCollector を作成する。
func NewMastodonCollector(cfg config.MastodonConfig, logger *slog.Logger) *MastodonCollector {
	return &MastodonCollector{
		Client:    NewClient(cfg.InstanceURL, cfg.AccessToken, logger),
		AccountID: cfg.AccountID,
		Logger:    logger,
	}
}

// SourceName はアーカイブディレクトリ名として使われる識別子を返す。
func (c *MastodonCollector) SourceName() string { return "mastodon" }

// Collect はすべての新規ステータスを収集して返す。
// sinceID が空でない場合、そのID以降のアイテムのみを返す。
func (c *MastodonCollector) Collect(ctx context.Context, sinceID string) ([]collector.CollectedItem, error) {
	var items []collector.CollectedItem
	var maxID string

	for {
		statuses, nextMaxID, err := c.Client.GetAccountStatuses(ctx, c.AccountID, GetStatusesOptions{
			SinceID:        sinceID,
			MaxID:          maxID,
			Limit:          40,
			ExcludeReblogs: true,
		})
		if err != nil {
			return nil, fmt.Errorf("fetching statuses (maxID=%q): %w", maxID, err)
		}

		for _, s := range statuses {
			item, err := FormatStatus(s)
			if err != nil {
				return nil, fmt.Errorf("formatting status %s: %w", s.ID, err)
			}
			items = append(items, item)
		}

		if nextMaxID == "" {
			break
		}
		maxID = nextMaxID

		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}

	c.Logger.Info("collected mastodon statuses", "count", len(items))
	return items, nil
}
