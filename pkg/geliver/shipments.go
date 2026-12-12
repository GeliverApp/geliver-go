package geliver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func validateShipmentAddresses(body map[string]any) error {
	for _, side := range []string{"sender", "recipient"} {
		id, _ := body[side+"AddressID"].(string)
		hasID := strings.TrimSpace(id) != ""
		hasAddress := body[side+"Address"] != nil
		if (side == "recipient" && hasID == hasAddress) || (side == "sender" && hasID && hasAddress) {
			return fmt.Errorf("provide exactly one of %sAddressID or %sAddress", side, side)
		}
	}
	return nil
}

type ListShipmentsResponse struct {
	Limit      *int       `json:"limit,omitempty"`
	Page       *int       `json:"page,omitempty"`
	TotalRows  *int       `json:"totalRows,omitempty"`
	TotalPages *int       `json:"totalPages,omitempty"`
	Data       []Shipment `json:"data"`
}

type ListParams struct {
	Limit               *int
	Page                *int
	SortBy              *string
	Filter              *string
	StartDate           *string
	EndDate             *string
	StatusFilter        *string
	InvoiceID           *string
	MerchantCode        *string
	OrderNumber         *string
	ProviderServiceCode *string
	StoreIdentifier     *string
	IsReturned          *bool
}

func normalizePackage(body map[string]any) map[string]any {
	payload := maps.Clone(body)
	for _, key := range []string{"length", "width", "height", "weight"} {
		if value := payload[key]; value != nil {
			payload[key] = fmt.Sprint(value)
		}
	}
	return payload
}

func normalizeShipment(body map[string]any) map[string]any {
	payload := normalizePackage(body)
	if order, ok := body["order"].(map[string]any); ok && order != nil {
		if order["sourceCode"] == nil || order["sourceCode"] == "" {
			order = maps.Clone(order)
			order["sourceCode"] = "SDK"
			payload["order"] = order
		}
	}
	return payload
}

func (c *Client) CreateShipment(ctx context.Context, body map[string]any) (*Shipment, error) {
	if err := validateShipmentAddresses(body); err != nil {
		return nil, err
	}
	var out Shipment
	if err := c.do(ctx, "POST", "/shipments", nil, normalizeShipment(body), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) CreateShipmentTyped(ctx context.Context, body any) (*Shipment, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	if ra, ok := m["recipientAddress"].(map[string]any); ok {
		if ph, okp := ra["phone"].(string); !okp || ph == "" {
			return nil, errors.New("phone is required for recipientAddress")
		}
	}
	return c.CreateShipment(ctx, m)
}

// CreateShipmentWithRecipientID creates a shipment using a recipient address ID (typed request).
func (c *Client) CreateShipmentWithRecipientID(ctx context.Context, req CreateShipmentWithRecipientID) (*Shipment, error) {
	return c.CreateShipmentTyped(ctx, req)
}

// CreateShipmentWithRecipientAddress creates a shipment using an inline recipient address (typed request).
func (c *Client) CreateShipmentWithRecipientAddress(ctx context.Context, req CreateShipmentWithRecipientAddress) (*Shipment, error) {
	return c.CreateShipmentTyped(ctx, req)
}

func (c *Client) GetShipment(ctx context.Context, shipmentID string) (*Shipment, error) {
	var out Shipment
	if err := c.do(ctx, "GET", "/shipments/"+url.PathEscape(shipmentID), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ListShipments(ctx context.Context, p *ListParams) (*ListShipmentsResponse, error) {
	q := url.Values{}
	if p != nil {
		if p.Limit != nil {
			q.Set("limit", itoa(*p.Limit))
		}
		if p.Page != nil {
			q.Set("page", itoa(*p.Page))
		}
		if p.SortBy != nil {
			q.Set("sortBy", *p.SortBy)
		}
		if p.Filter != nil {
			q.Set("filter", *p.Filter)
		}
		if p.StartDate != nil {
			q.Set("startDate", *p.StartDate)
		}
		if p.EndDate != nil {
			q.Set("endDate", *p.EndDate)
		}
		if p.StatusFilter != nil {
			q.Set("statusFilter", *p.StatusFilter)
		}
		if p.InvoiceID != nil {
			q.Set("invoiceID", *p.InvoiceID)
		}
		if p.MerchantCode != nil {
			q.Set("merchantCode", *p.MerchantCode)
		}
		if p.OrderNumber != nil {
			q.Set("orderNumber", *p.OrderNumber)
		}
		if p.ProviderServiceCode != nil {
			q.Set("providerServiceCode", *p.ProviderServiceCode)
		}
		if p.StoreIdentifier != nil {
			q.Set("storeIdentifier", *p.StoreIdentifier)
		}
		if p.IsReturned != nil {
			q.Set("isReturned", btoa(*p.IsReturned))
		}
	}
	// The API may return either an envelope with pagination or a plain array.
	var out ListShipmentsResponse
	if err := c.doRequest(ctx, "GET", "/shipments", q, nil, &out.Data, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpdatePackage(ctx context.Context, shipmentID string, body map[string]any) (*Shipment, error) {
	var out Shipment
	if err := c.do(ctx, "PATCH", "/shipments/"+url.PathEscape(shipmentID), nil, normalizePackage(body), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpdatePackageTyped(ctx context.Context, shipmentID string, body UpdatePackageRequest) (*Shipment, error) {
	var out Shipment
	if err := c.do(ctx, "PATCH", "/shipments/"+url.PathEscape(shipmentID), nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) CancelShipment(ctx context.Context, shipmentID string) (*Shipment, error) {
	var out Shipment
	if err := c.do(ctx, "DELETE", "/shipments/"+url.PathEscape(shipmentID), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) CloneShipment(ctx context.Context, shipmentID string) (*Shipment, error) {
	var out Shipment
	if err := c.do(ctx, "POST", "/shipments/"+url.PathEscape(shipmentID), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// WaitForOffers polls until the cheapest offer is available or all offers are ready.
func (c *Client) WaitForOffers(ctx context.Context, shipmentID string, interval time.Duration, timeout time.Duration) (map[string]any, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	for {
		s, err := c.GetShipment(ctx, shipmentID)
		if err != nil {
			return nil, err
		}
		offers := s.Offers
		if offers != nil && (offers.PercentageCompleted == 100 || offers.Cheapest != nil) {
			result := map[string]any{
				"percentageCompleted": offers.PercentageCompleted,
				"cheapest":            nil,
				"fastest":             nil,
				"list":                offers.List,
			}
			if offers.Cheapest != nil {
				result["cheapest"] = offers.Cheapest
			}
			if offers.Fastest != nil {
				result["fastest"] = offers.Fastest
			}
			return result, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(interval):
		}
	}
}

func (c *Client) WaitForTrackingNumber(ctx context.Context, shipmentID string, interval time.Duration, timeout time.Duration) (*Shipment, error) {
	start := time.Now()
	for {
		s, err := c.GetShipment(ctx, shipmentID)
		if err != nil {
			return nil, err
		}
		if s.TrackingNumber != "" {
			return s, nil
		}
		if time.Since(start) > timeout {
			return nil, errors.New("timeout waiting for tracking number")
		}
		time.Sleep(interval)
	}
}

// CreateReturnShipment creates a return shipment without purchasing the label yet.
// Use CreateReturnTransaction to create the return and purchase the label immediately.
func (c *Client) CreateReturnShipment(ctx context.Context, shipmentID string, body ReturnShipmentRequest) (*Shipment, error) {
	if body.WillAccept {
		return nil, errors.New("CreateReturnShipment does not support WillAccept=true; use CreateReturnTransaction")
	}
	body.IsReturn = true
	body.WillAccept = false
	if body.Count <= 0 {
		body.Count = 1
	}
	var out Shipment
	if err := c.do(ctx, "POST", "/shipments/"+url.PathEscape(shipmentID), nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Label downloads
func (c *Client) DownloadURL(ctx context.Context, url string) ([]byte, error) {
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		return nil, fmt.Errorf("download error: %d", res.StatusCode)
	}
	return io.ReadAll(res.Body)
}

func (c *Client) DownloadResponsiveURL(ctx context.Context, url string) (string, error) {
	b, err := c.DownloadURL(ctx, url)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (c *Client) DownloadShipmentLabel(ctx context.Context, shipmentID string) ([]byte, error) {
	s, err := c.GetShipment(ctx, shipmentID)
	if err != nil {
		return nil, err
	}
	if s.LabelURL == "" {
		return nil, errors.New("shipment has no labelURL")
	}
	return c.DownloadURL(ctx, s.LabelURL)
}

func itoa(i int) string { return fmt.Sprintf("%d", i) }
func btoa(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
