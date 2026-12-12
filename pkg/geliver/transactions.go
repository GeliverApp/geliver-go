package geliver

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

// AcceptOffer purchases a label using offerID and returns a typed Transaction.
func (c *Client) AcceptOffer(ctx context.Context, offerID string) (*Transaction, error) {
	body := map[string]any{"offerID": offerID}
	var out Transaction
	if err := c.do(ctx, "POST", "/transactions", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateReturnTransaction creates a return shipment and purchases the label immediately.
func (c *Client) CreateReturnTransaction(ctx context.Context, shipmentID string, body ReturnShipmentRequest) (*Transaction, error) {
	body.IsReturn = true
	body.WillAccept = true
	if body.Count <= 0 {
		body.Count = 1
	}
	var out Transaction
	if err := c.do(ctx, "POST", "/shipments/"+url.PathEscape(shipmentID), nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateTransaction performs one-step label purchase by posting shipment details directly to /transactions.
// The body is similar to CreateShipment; server creates shipment and returns a Transaction.
func (c *Client) CreateTransaction(ctx context.Context, body map[string]any) (*Transaction, error) {
	shipment, ok := body["shipment"].(map[string]any)
	if !ok {
		shipment = body
	}
	if err := validateShipmentAddresses(shipment); err != nil {
		return nil, err
	}
	if ra, ok := shipment["recipientAddress"].(map[string]any); ok {
		if ph, okp := ra["phone"].(string); !okp || ph == "" {
			return nil, fmt.Errorf("phone is required for recipientAddress")
		}
	}
	shipment = normalizeShipment(shipment)
	var out Transaction
	wrapper := map[string]any{"shipment": shipment}
	providerAccountID := body["providerAccountID"]
	if providerAccountID == nil {
		providerAccountID = shipment["providerAccountID"]
	}
	if providerAccountID != nil {
		wrapper["providerAccountID"] = providerAccountID
		delete(shipment, "providerAccountID")
	}
	providerServiceCode := body["providerServiceCode"]
	if providerServiceCode == nil {
		providerServiceCode = shipment["providerServiceCode"]
	}
	if providerServiceCode != nil {
		wrapper["providerServiceCode"] = providerServiceCode
		delete(shipment, "providerServiceCode")
	}
	if err := c.do(ctx, "POST", "/transactions", nil, wrapper, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateTransactionWithRecipientAddress typed helper for one-step purchase.
func (c *Client) CreateTransactionWithRecipientAddress(ctx context.Context, req CreateShipmentWithRecipientAddress) (*Transaction, error) {
	b, _ := json.Marshal(req)
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	return c.CreateTransaction(ctx, m)
}

// CreateTransactionWithRecipientID typed helper for one-step purchase.
func (c *Client) CreateTransactionWithRecipientID(ctx context.Context, req CreateShipmentWithRecipientID) (*Transaction, error) {
	b, _ := json.Marshal(req)
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	return c.CreateTransaction(ctx, m)
}
