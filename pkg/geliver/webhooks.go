package geliver

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// VerifyWebhookSignature authenticates the raw request body before JSON decoding.
func VerifyWebhookSignature(body []byte, headers http.Header, secret string) bool {
	return verifyWebhookAt(body, headers, secret, time.Now().Unix())
}

func verifyWebhookAt(body []byte, headers http.Header, secret string, now int64) bool {
	values := make(map[string]string, 3)
	for name, entries := range headers {
		key := http.CanonicalHeaderKey(name)
		switch key {
		case "X-Geliver-Timestamp", "X-Geliver-Delivery-Id", "X-Geliver-Signature":
			if _, seen := values[key]; seen || len(entries) != 1 {
				return false
			}
			values[key] = entries[0]
		}
	}
	timestamp := values["X-Geliver-Timestamp"]
	deliveryID := values["X-Geliver-Delivery-Id"]
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || seconds < now-300 || seconds > now+300 || secret == "" || deliveryID == "" {
		return false
	}
	digest, ok := strings.CutPrefix(values["X-Geliver-Signature"], "v1=")
	if !ok || len(digest) != sha256.Size*2 {
		return false
	}
	actual, err := hex.DecodeString(digest)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "." + deliveryID + "."))
	mac.Write(body)
	return hmac.Equal(mac.Sum(nil), actual)
}

// TestWebhookByID sends a test using the stored subscription and its signing secret.
func (c *Client) TestWebhookByID(ctx context.Context, webhookID string) (map[string]any, error) {
	var out map[string]any
	err := c.do(ctx, "PUT", "/webhook", nil, map[string]string{"id": webhookID}, &out)
	return out, err
}

func (c *Client) CreateWebhook(ctx context.Context, url string, typ *string) (map[string]any, error) {
	body := map[string]any{"url": url}
	if typ != nil {
		body["type"] = *typ
	}
	var out map[string]any
	if err := c.do(ctx, "POST", "/webhook", nil, body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Webhook is a registered event subscription.
type Webhook struct {
	ID             string `json:"id"`
	OrganizationID string `json:"organizationID"`
	Type           string `json:"type"`
	URL            string `json:"url"`
	HeaderName     string `json:"headerName"`
	HeaderValue    string `json:"headerValue"`
	IsActive       bool   `json:"isActive"`
	CreatedAt      string `json:"createdAt"`
	UpdatedAt      string `json:"updatedAt"`
}

// ListWebhooks returns the registered webhook subscriptions.
func (c *Client) ListWebhooks(ctx context.Context) ([]Webhook, error) {
	var out []Webhook
	if err := c.do(ctx, "GET", "/webhook", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) DeleteWebhook(ctx context.Context, webhookID string) (map[string]any, error) {
	var out map[string]any
	if err := c.do(ctx, "DELETE", "/webhook/"+webhookID, nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) TestWebhook(ctx context.Context, typ, url string) (map[string]any, error) {
	body := map[string]any{"type": typ, "url": url}
	var out map[string]any
	if err := c.do(ctx, "PUT", "/webhook", nil, body, &out); err != nil {
		return nil, err
	}
	return out, nil
}
