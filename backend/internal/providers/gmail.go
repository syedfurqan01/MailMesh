package providers

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type GmailClient struct {
	HTTP *http.Client
}

func (c *GmailClient) client() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 25 * time.Second}
}

func (c *GmailClient) ListInbox(ctx context.Context, accessToken, pageToken string, maxResults int) (*ListResult, error) {
	if maxResults <= 0 || maxResults > 50 {
		maxResults = 25
	}
	q := url.Values{}
	q.Set("maxResults", fmt.Sprintf("%d", maxResults))
	q.Set("labelIds", "INBOX")
	if pageToken != "" {
		q.Set("pageToken", pageToken)
	}
	listURL := "https://gmail.googleapis.com/gmail/v1/users/me/messages?" + q.Encode()
	var list struct {
		Messages []struct {
			ID string `json:"id"`
		} `json:"messages"`
		NextPageToken string `json:"nextPageToken"`
	}
	if err := c.getJSON(ctx, accessToken, listURL, &list); err != nil {
		return nil, err
	}
	out := &ListResult{NextPageToken: list.NextPageToken}
	for _, m := range list.Messages {
		detail, err := c.GetMessage(ctx, accessToken, m.ID)
		if err != nil {
			continue
		}
		out.Messages = append(out.Messages, detail.MessageSummary)
	}
	return out, nil
}

func (c *GmailClient) GetMessage(ctx context.Context, accessToken, id string) (*MessageDetail, error) {
	u := fmt.Sprintf("https://gmail.googleapis.com/gmail/v1/users/me/messages/%s?format=full", url.PathEscape(id))
	var raw map[string]any
	if err := c.getJSON(ctx, accessToken, u, &raw); err != nil {
		return nil, err
	}
	return parseGmailMessage(raw), nil
}

func parseGmailMessage(raw map[string]any) *MessageDetail {
	d := &MessageDetail{MessageSummary: MessageSummary{Provider: "gmail"}}
	if id, ok := raw["id"].(string); ok {
		d.ID = id
	}
	if sn, ok := raw["snippet"].(string); ok {
		d.Snippet = sn
	}
	if labelIDs, ok := raw["labelIds"].([]any); ok {
		unread := true
		for _, l := range labelIDs {
			if s, ok := l.(string); ok && s == "UNREAD" {
				unread = true
				break
			}
			if s, ok := l.(string); ok && s == "INBOX" {
				// keep
			}
		}
		// Gmail: absence of UNREAD means read
		hasUnread := false
		for _, l := range labelIDs {
			if s, ok := l.(string); ok && s == "UNREAD" {
				hasUnread = true
			}
		}
		d.IsRead = !hasUnread
		_ = unread
	}
	if payload, ok := raw["payload"].(map[string]any); ok {
		headers, _ := payload["headers"].([]any)
		for _, h := range headers {
			hm, _ := h.(map[string]any)
			name, _ := hm["name"].(string)
			val, _ := hm["value"].(string)
			switch strings.ToLower(name) {
			case "subject":
				d.Subject = val
			case "from":
				d.FromName, d.FromEmail = splitAddr(val)
			case "to":
				d.To = splitAddrs(val)
			case "cc":
				d.CC = splitAddrs(val)
			case "date":
				if t, err := time.Parse(time.RFC1123Z, val); err == nil {
					d.ReceivedAt = t
				} else if t, err := time.Parse(time.RFC1123, val); err == nil {
					d.ReceivedAt = t
				}
			}
		}
		d.BodyText, d.BodyHTML = extractGmailBody(payload)
	}
	if d.ReceivedAt.IsZero() {
		if ms, ok := raw["internalDate"].(string); ok {
			var n int64
			fmt.Sscanf(ms, "%d", &n)
			if n > 0 {
				d.ReceivedAt = time.UnixMilli(n).UTC()
			}
		}
	}
	return d
}

func extractGmailBody(payload map[string]any) (text, html string) {
	if body, ok := payload["body"].(map[string]any); ok {
		if data, ok := body["data"].(string); ok && data != "" {
			if b, err := base64.RawURLEncoding.DecodeString(data); err == nil {
				text = string(b)
			}
		}
	}
	parts, _ := payload["parts"].([]any)
	for _, p := range parts {
		pm, _ := p.(map[string]any)
		mime, _ := pm["mimeType"].(string)
		body, _ := pm["body"].(map[string]any)
		data, _ := body["data"].(string)
		if data == "" {
			if nested, ok := pm["parts"].([]any); ok {
				// one level nested multipart
				for _, n := range nested {
					nm, _ := n.(map[string]any)
					nmime, _ := nm["mimeType"].(string)
					nbody, _ := nm["body"].(map[string]any)
					ndata, _ := nbody["data"].(string)
					if ndata == "" {
						continue
					}
					b, err := base64.RawURLEncoding.DecodeString(ndata)
					if err != nil {
						continue
					}
					if nmime == "text/plain" && text == "" {
						text = string(b)
					}
					if nmime == "text/html" && html == "" {
						html = string(b)
					}
				}
			}
			continue
		}
		b, err := base64.RawURLEncoding.DecodeString(data)
		if err != nil {
			continue
		}
		if mime == "text/plain" && text == "" {
			text = string(b)
		}
		if mime == "text/html" && html == "" {
			html = string(b)
		}
	}
	return text, html
}

func (c *GmailClient) getJSON(ctx context.Context, token, rawURL string, dest any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := c.client().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode >= 400 {
		return fmt.Errorf("gmail api status=%d", resp.StatusCode)
	}
	return json.Unmarshal(b, dest)
}

func splitAddr(s string) (name, email string) {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, "<"); i >= 0 {
		name = strings.Trim(s[:i], " \"")
		email = strings.Trim(s[i+1:], "> ")
		return name, email
	}
	return "", s
}

func splitAddrs(s string) []string {
	parts := strings.Split(s, ",")
	var out []string
	for _, p := range parts {
		_, e := splitAddr(strings.TrimSpace(p))
		if e != "" {
			out = append(out, e)
		}
	}
	return out
}
