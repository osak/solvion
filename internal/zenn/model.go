package zenn

import "time"

// 一覧 API レスポンス
type ArticlesResponse struct {
	Articles []Article `json:"articles"`
	NextPage *int      `json:"next_page"` // null なら最終ページ
}

type ScrapsResponse struct {
	Scraps   []Scrap `json:"scraps"`
	NextPage *int    `json:"next_page"`
}

// 記事一覧の1アイテム (summaryのみ)
type Article struct {
	ID               int       `json:"id"`
	Slug             string    `json:"slug"`
	Title            string    `json:"title"`
	PostType         string    `json:"post_type"`
	ArticleType      string    `json:"article_type"` // "tech" or "idea"
	Emoji            string    `json:"emoji"`
	BodyLettersCount int       `json:"body_letters_count"`
	CommentsCount    int       `json:"comments_count"`
	LikedCount       int       `json:"liked_count"`
	BookmarkedCount  int       `json:"bookmarked_count"`
	PublishedAt      time.Time `json:"published_at"`
	BodyUpdatedAt    time.Time `json:"body_updated_at"`
	Path             string    `json:"path"`
	User             User      `json:"user"`
	Topics           []Topic   `json:"topics"`
}

// 記事詳細 (body_html, toc 含む)
type ArticleDetail struct {
	Article
	BodyHTML string `json:"body_html"`
}

type ArticleDetailResponse struct {
	Article ArticleDetail `json:"article"`
}

// スクラップ
type Scrap struct {
	ID                   int        `json:"id"`
	Slug                 string     `json:"slug"`
	Title                string     `json:"title"`
	Closed               bool       `json:"closed"`
	ClosedAt             *time.Time `json:"closed_at"`
	Archived             bool       `json:"archived"`
	LikedCount           int        `json:"liked_count"`
	CommentsCount        int        `json:"comments_count"`
	CreatedAt            time.Time  `json:"created_at"`
	LastCommentCreatedAt time.Time  `json:"last_comment_created_at"`
	Path                 string     `json:"path"`
	Unlisted             bool       `json:"unlisted"`
	Topics               []Topic    `json:"topics"`
	User                 User       `json:"user"`
}

type ScrapDetail struct {
	Scrap
	Comments []Comment `json:"comments"`
}

type ScrapDetailResponse struct {
	Scrap ScrapDetail `json:"scrap"`
}

type Comment struct {
	ID         int       `json:"id"`
	Slug       string    `json:"slug"`
	BodyHTML   string    `json:"body_html"`
	LikedCount int       `json:"liked_count"`
	CreatedAt  time.Time `json:"created_at"`
	User       User      `json:"user"`
	Children   []Comment `json:"children"`
}

type User struct {
	ID             int    `json:"id"`
	Username       string `json:"username"`
	Name           string `json:"name"`
	AvatarSmallURL string `json:"avatar_small_url"`
}

type Topic struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	ImageURL    string `json:"image_url"`
}
