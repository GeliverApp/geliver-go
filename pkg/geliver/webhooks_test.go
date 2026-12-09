package geliver

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"testing"
)

func TestWebhookBackendVector(t *testing.T) {
	body := []byte(`{"x":1}`)
	const now = 1700000000
	headers := http.Header{
		"X-Geliver-Timestamp":   {"1700000000"},
		"X-Geliver-Delivery-Id": {"delivery"},
		"x-geliver-signature":   {"v1=6ba2ba74a63da70c48428ef13db428c27dbf0d07119b151d8b63612e5261ad65"},
	}
	for _, delta := range []int64{-301, -300, 0, 300, 301} {
		if got := verifyWebhookAt(body, headers, "secret", now+delta); got != (delta >= -300 && delta <= 300) {
			t.Errorf("clock offset %d: got %v", delta, got)
		}
	}
	if verifyWebhookAt(append(body, ' '), headers, "secret", now) ||
		verifyWebhookAt(body, headers, "wrong", now) || verifyWebhookAt(body, nil, "secret", now) {
		t.Fatal("accepted invalid delivery")
	}
	for _, tc := range []struct{ key, value string }{
		{"X-Geliver-Delivery-Id", "other"}, {"x-geliver-signature", "v2=00"},
		{"x-geliver-signature", "v1=badhex"}, {"X-Geliver-Timestamp", ""},
	} {
		h := headers.Clone()
		h[tc.key] = []string{tc.value}
		if verifyWebhookAt(body, h, "secret", now) {
			t.Errorf("accepted %s = %q", tc.key, tc.value)
		}
	}
}

func TestWebhookByIDRequest(t *testing.T) {
	c := NewClient("test")
	c.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		var payload map[string]string
		if r.Method != "PUT" || r.URL.Path != "/api/v1/webhook" || json.NewDecoder(r.Body).Decode(&payload) != nil ||
			!reflect.DeepEqual(payload, map[string]string{"id": "hook-1"}) {
			t.Fatal("unexpected signed test request")
		}
		return jsonResp(200, map[string]any{"result": true}), nil
	})}
	if _, err := c.TestWebhookByID(context.Background(), "hook-1"); err != nil {
		t.Fatal(err)
	}
}
