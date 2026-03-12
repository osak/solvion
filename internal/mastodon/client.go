package mastodon

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strconv"

	jsonv2 "encoding/json/v2"
)

// GetStatusesOptions は GetAccountStatuses のクエリパラメータオプション。
type GetStatusesOptions struct {
	SinceID        string
	MaxID          string
	Limit          int
	ExcludeReblogs bool
}

// Client は Mastodon API クライアント。
type Client struct {
	InstanceURL string
	AccessToken string
	HTTPClient  *http.Client
	Logger      *slog.Logger
}

// NewClient は新しい Client を作成する。
func NewClient(instanceURL, accessToken string, logger *slog.Logger) *Client {
	return &Client{
		InstanceURL: instanceURL,
		AccessToken: accessToken,
		HTTPClient:  &http.Client{},
		Logger:      logger,
	}
}

// linkNextMaxIDRe は Link ヘッダーの rel="next" エントリから max_id を抽出する正規表現。
var linkNextMaxIDRe = regexp.MustCompile(`<[^>]*[?&]max_id=([^&>]+)[^>]*>;\s*rel="next"`)

// GetAccountStatuses は指定アカウントのステータス一覧を取得する。
// nextMaxID が空文字列なら最終ページ。
func (c *Client) GetAccountStatuses(ctx context.Context, accountID string, opts GetStatusesOptions) ([]Status, string, error) {
	endpoint := fmt.Sprintf("%s/api/v1/accounts/%s/statuses", c.InstanceURL, url.PathEscape(accountID))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, "", fmt.Errorf("creating request: %w", err)
	}

	q := req.URL.Query()
	if opts.SinceID != "" {
		q.Set("since_id", opts.SinceID)
	}
	if opts.MaxID != "" {
		q.Set("max_id", opts.MaxID)
	}
	if opts.Limit > 0 {
		q.Set("limit", strconv.Itoa(opts.Limit))
	}
	if opts.ExcludeReblogs {
		q.Set("exclude_reblogs", "true")
	}
	req.URL.RawQuery = q.Encode()

	req.Header.Set("Authorization", "Bearer "+c.AccessToken)

	c.Logger.Debug("fetching statuses", "url", req.URL.String())

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, "", fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", fmt.Errorf("reading response body: %w", err)
	}

	var statuses []Status
	if err := jsonv2.Unmarshal(body, &statuses); err != nil {
		return nil, "", fmt.Errorf("parsing response: %w", err)
	}

	nextMaxID := parseLinkNextMaxID(resp.Header.Get("Link"))

	c.Logger.Debug("fetched statuses", "count", len(statuses), "nextMaxID", nextMaxID)

	return statuses, nextMaxID, nil
}

// parseLinkNextMaxID は Link ヘッダーから rel="next" の max_id を抽出する。
// パース失敗時は空文字列を返す。
func parseLinkNextMaxID(linkHeader string) string {
	if linkHeader == "" {
		return ""
	}
	matches := linkNextMaxIDRe.FindStringSubmatch(linkHeader)
	if len(matches) < 2 {
		return ""
	}
	return matches[1]
}
