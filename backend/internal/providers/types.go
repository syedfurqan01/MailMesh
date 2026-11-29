package providers

import "time"

type MessageSummary struct {
	ID             string    `json:"id"`
	AccountID      string    `json:"account_id"`
	Provider       string    `json:"provider"`
	Subject        string    `json:"subject"`
	Snippet        string    `json:"snippet"`
	FromName       string    `json:"from_name"`
	FromEmail      string    `json:"from_email"`
	ReceivedAt     time.Time `json:"received_at"`
	IsRead         bool      `json:"is_read"`
	HasAttachments bool      `json:"has_attachments"`
}

type MessageDetail struct {
	MessageSummary
	To       []string `json:"to"`
	CC       []string `json:"cc"`
	BodyText string   `json:"body_text"`
	BodyHTML string   `json:"body_html,omitempty"`
}

type ListResult struct {
	Messages      []MessageSummary `json:"messages"`
	NextPageToken string           `json:"next_page_token,omitempty"`
}
