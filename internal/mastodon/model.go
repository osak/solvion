package mastodon

import "time"

type Status struct {
	ID                 string           `json:"id"`
	CreatedAt          time.Time        `json:"created_at"`
	InReplyToID        *string          `json:"in_reply_to_id"`
	InReplyToAccountID *string          `json:"in_reply_to_account_id"`
	Sensitive          bool             `json:"sensitive"`
	SpoilerText        string           `json:"spoiler_text"`
	Visibility         string           `json:"visibility"` // "public", "unlisted", "private", "direct"
	Language           *string          `json:"language"`
	URI                string           `json:"uri"`
	URL                *string          `json:"url"`
	RepliesCount       int              `json:"replies_count"`
	ReblogsCount       int              `json:"reblogs_count"`
	FavouritesCount    int              `json:"favourites_count"`
	Content            string           `json:"content"` // HTML
	Reblog             *Status          `json:"reblog"`
	Account            Account          `json:"account"`
	MediaAttachments   []MediaAttachment `json:"media_attachments"`
	Mentions           []Mention        `json:"mentions"`
	Tags               []Tag            `json:"tags"`
	Application        *Application     `json:"application"`
}

type Account struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	Acct        string `json:"acct"`
	DisplayName string `json:"display_name"`
	URL         string `json:"url"`
}

type MediaAttachment struct {
	ID          string  `json:"id"`
	Type        string  `json:"type"` // "image", "video", "gifv", "audio", "unknown"
	URL         string  `json:"url"`
	PreviewURL  string  `json:"preview_url"`
	Description *string `json:"description"`
}

type Mention struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Acct     string `json:"acct"`
	URL      string `json:"url"`
}

type Tag struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Application struct {
	Name    string  `json:"name"`
	Website *string `json:"website"`
}
