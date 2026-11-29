package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type OutlookClient struct {
	HTTP *http.Client
}

func (c *OutlookClient) client() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 25 * time.Second}
}

func (c *OutlookClient) ListInbox(ctx context.Context, accessToken, pageToken string, maxResults int) (*ListResult, error) {
	if maxResults <= 0 || maxResults > 50 {
		maxResults = 25
	}
	var rawURL string
	if pageToken != "" {
		rawURL = pageToken // Graph nextLink is a full URL
	} else {
		q := url.Values{}
		q.Set("$top", fmt.Sprintf("%d", maxResults))
		q.Set("$orderby", "receivedDateTime desc")
		q.Set("$select", "id,subject,bodyPreview,from,receivedDateTime,isRead,hasAttachments")
		rawURL = "https://graph.microsoft.com/v1.0/me/mailFolders/inbox/messages?" + q.Encode()
	}
	var raw struct {
		Value    []map[string]any `json:"value"`
		NextLink string           `json:"@odata.nextLink"`
	}
	if err := c.getJSON(ctx, accessToken, rawURL, &raw); err != nil {
		return nil, err
	}
	out := &ListResult{NextPageToken: raw.NextLink}
	for _, m := range raw.Value {
		out.Messages = append(out.Messages, parseOutlookSummary(m))
	}
	return out, nil
}

func (c *OutlookClient) GetMessage(ctx context.Context, accessToken, id string) (*MessageDetail, error) {
	u := fmt.Sprintf("https://graph.microsoft.com/v1.0/me/messages/%s?$select=id,subject,bodyPreview,from,toRecipients,ccRecipients,receivedDateTime,isRead,hasAttachments,body", url.PathEscape(id))
	var raw map[string]any
	if err := c.getJSON(ctx, accessToken, u, &raw); err != nil {
		return nil, err
	}
	sum := parseOutlookSummary(raw)
	d := &MessageDetail{MessageSummary: sum}
	if body, ok := raw["body"].(map[string]any); ok {
		content, _ := body["content"].(string)
		ctype, _ := body["contentType"].(string)
		if strings.EqualFold(ctype, "html") {
			d.BodyHTML = content
			d.BodyText = stripTagsRough(content)
		} else {
			d.BodyText = content
		}
	}
	d.To = recipients(raw["toRecipients"])
	d.CC = recipients(raw["ccRecipients"])
	return d, nil
}

func parseOutlookSummary(m map[string]any) MessageSummary {
	s := MessageSummary{Provider: "outlook"}
	s.ID, _ = m["id"].(string)
	s.Subject, _ = m["subject"].(string)
	s.Snippet, _ = m["bodyPreview"].(string)
	if from, ok := m["from"].(map[string]any); ok {
		if ea, ok := from["emailAddress"].(map[string]any); ok {
			s.FromName, _ = ea["name"].(string)
			s.FromEmail, _ = ea["address"].(string)
		}
	}
	if v, ok := m["isRead"].(bool); ok {
		s.IsRead = v
	}
	if v, ok := m["hasAttachments"].(bool); ok {
		s.HasAttachments = v
	}
	if rs, ok := m["receivedDateTime"].(string); ok {
		if t, err := time.Parse(time.RFC3339, rs); err == nil {
			s.ReceivedAt = t
		}
	}
	return s
}

func recipients(v any) []string {
	arr, ok := v.([]any)
	if !ok {
		return nil
	}
	var out []string
	for _, item := range arr {
		im, _ := item.(map[string]any)
		ea, _ := im["emailAddress"].(map[string]any)
		if addr, ok := ea["address"].(string); ok {
			out = append(out, addr)
		}
	}
	return out
}

func stripTagsRough(s string) string {
	var b strings.Builder
	in := false
	for _, r := range s {
		switch {
		case r == '<':
			in = true
		case r == '>':
			in = false
		case !in:
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

func (c *OutlookClient) getJSON(ctx context.Context, token, rawURL string, dest any) error {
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
		return fmt.Errorf("graph api status=%d", resp.StatusCode)
	}
	return json.Unmarshal(b, dest)
}
