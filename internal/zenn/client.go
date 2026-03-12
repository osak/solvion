package zenn

import (
	"context"
	jsonv2 "encoding/json/v2"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
)

// Client は Zenn の公開 API へアクセスする HTTP クライアント。
type Client struct {
	BaseURL    string // デフォルト "https://zenn.dev"
	HTTPClient *http.Client
	Logger     *slog.Logger
}

// NewClient は新しい Client を生成する。
func NewClient(logger *slog.Logger) *Client {
	return &Client{
		BaseURL:    "https://zenn.dev",
		HTTPClient: &http.Client{},
		Logger:     logger,
	}
}

// get は指定 URL に GET リクエストを送り、レスポンスボディを v に JSON デコードする。
func (c *Client) get(ctx context.Context, rawURL string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return fmt.Errorf("building request: %w", err)
	}
	req.Header.Set("User-Agent", "solvion/1.0")

	c.Logger.DebugContext(ctx, "zenn API request", "url", rawURL)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %d for %s", resp.StatusCode, rawURL)
	}

	if err := jsonv2.UnmarshalRead(resp.Body, v); err != nil {
		return fmt.Errorf("decoding response: %w", err)
	}
	return nil
}

// GetArticles は指定ユーザーの記事一覧を取得する（指定ページ）。
func (c *Client) GetArticles(ctx context.Context, username string, page int) (ArticlesResponse, error) {
	u, _ := url.Parse(c.BaseURL + "/api/articles")
	q := u.Query()
	q.Set("username", username)
	q.Set("order", "latest")
	q.Set("page", fmt.Sprintf("%d", page))
	u.RawQuery = q.Encode()

	var resp ArticlesResponse
	if err := c.get(ctx, u.String(), &resp); err != nil {
		return ArticlesResponse{}, fmt.Errorf("GetArticles(username=%s, page=%d): %w", username, page, err)
	}
	return resp, nil
}

// GetArticleDetail は指定 slug の記事詳細を取得する。
func (c *Client) GetArticleDetail(ctx context.Context, slug string) (ArticleDetailResponse, error) {
	rawURL := c.BaseURL + "/api/articles/" + url.PathEscape(slug)

	var resp ArticleDetailResponse
	if err := c.get(ctx, rawURL, &resp); err != nil {
		return ArticleDetailResponse{}, fmt.Errorf("GetArticleDetail(slug=%s): %w", slug, err)
	}
	return resp, nil
}

// GetScraps は指定ユーザーのスクラップ一覧を取得する（指定ページ）。
func (c *Client) GetScraps(ctx context.Context, username string, page int) (ScrapsResponse, error) {
	u, _ := url.Parse(c.BaseURL + "/api/scraps")
	q := u.Query()
	q.Set("username", username)
	q.Set("order", "latest")
	q.Set("page", fmt.Sprintf("%d", page))
	u.RawQuery = q.Encode()

	var resp ScrapsResponse
	if err := c.get(ctx, u.String(), &resp); err != nil {
		return ScrapsResponse{}, fmt.Errorf("GetScraps(username=%s, page=%d): %w", username, page, err)
	}
	return resp, nil
}

// GetScrapDetail は指定 slug のスクラップ詳細を取得する。
func (c *Client) GetScrapDetail(ctx context.Context, slug string) (ScrapDetailResponse, error) {
	rawURL := c.BaseURL + "/api/scraps/" + url.PathEscape(slug)

	var resp ScrapDetailResponse
	if err := c.get(ctx, rawURL, &resp); err != nil {
		return ScrapDetailResponse{}, fmt.Errorf("GetScrapDetail(slug=%s): %w", slug, err)
	}
	return resp, nil
}
