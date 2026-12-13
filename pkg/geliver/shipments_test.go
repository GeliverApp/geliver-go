package geliver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"testing"
	"time"
)

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func jsonResp(status int, v any) *http.Response {
	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(v)
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(&buf),
	}
}

func TestListShipments(t *testing.T) {
	c := NewClient("test")
	c.BaseURL = "https://example.test"
	c.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		if ua := r.Header.Get("User-Agent"); ua != DefaultUserAgent {
			t.Fatalf("expected User-Agent=%q, got %q", DefaultUserAgent, ua)
		}
		if r.Method == "GET" && r.URL.Path == "/shipments" {
			return jsonResp(200, map[string]any{
				"result":     true,
				"limit":      2,
				"page":       1,
				"totalRows":  2,
				"totalPages": 1,
				"data":       []map[string]any{{"id": "s1"}, {"id": "s2"}},
			}), nil
		}
		return jsonResp(404, map[string]any{}), nil
	})}
	out, err := c.ListShipments(context.Background(), &ListParams{Limit: ptrInt(2)})
	if err != nil {
		t.Fatal(err)
	}
	if out.Limit == nil || *out.Limit != 2 || out.Page == nil || *out.Page != 1 ||
		out.TotalRows == nil || *out.TotalRows != 2 || out.TotalPages == nil || *out.TotalPages != 1 {
		t.Fatalf("lost pagination: %+v", out)
	}
	if len(out.Data) != 2 {
		t.Fatalf("expected 2, got %d", len(out.Data))
	}
}

func TestCreateIncomingShipmentKeepsAddressDirection(t *testing.T) {
	c := NewClient("test")
	c.BaseURL = "https://example.test"
	c.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != "POST" || r.URL.Path != "/shipments" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["isReturn"] != true {
			t.Fatalf("unexpected body: %v", body)
		}
		recipient, ok := body["recipientAddress"].(map[string]any)
		if !ok || recipient["name"] != "Customer" {
			t.Fatalf("unexpected recipient address: %v", body["recipientAddress"])
		}
		if _, exists := body["senderAddressID"]; exists {
			t.Fatalf("unexpected senderAddressID: %v", body["senderAddressID"])
		}
		if _, exists := body["senderAddress"]; exists {
			t.Fatalf("unexpected senderAddress: %v", body["senderAddress"])
		}
		return jsonResp(200, map[string]any{"result": true, "data": map[string]any{"id": "incoming-1"}}), nil
	})}
	isReturn := true
	shipment, err := c.CreateShipmentWithRecipientAddress(context.Background(), CreateShipmentWithRecipientAddress{
		CreateShipmentRequestBase: CreateShipmentRequestBase{
			IsReturn: &isReturn,
		},
		RecipientAddress: Address{Name: "Customer", Phone: "+905051234567", Address1: "A"},
	})
	if err != nil || shipment.ID != "incoming-1" {
		t.Fatalf("unexpected shipment: %v, %v", shipment, err)
	}
}

func TestCreateIncomingShipmentAddressCombinations(t *testing.T) {
	isReturn := true
	sender := Address{Name: "Merchant", Phone: "+905051234567", Address1: "A"}
	recipient := Address{Name: "Customer", Phone: "+905051234568", Address1: "B"}
	cases := []struct {
		name         string
		body         any
		senderKey    string
		recipientKey string
	}{
		{"default-inline", CreateShipmentWithRecipientAddress{CreateShipmentRequestBase: CreateShipmentRequestBase{IsReturn: &isReturn}, RecipientAddress: recipient}, "", "recipientAddress"},
		{"id-id", CreateShipmentWithRecipientID{CreateShipmentRequestBase: CreateShipmentRequestBase{IsReturn: &isReturn, SenderAddressID: "merchant-1"}, RecipientAddressID: "customer-1"}, "senderAddressID", "recipientAddressID"},
		{"id-inline", CreateShipmentWithRecipientAddress{CreateShipmentRequestBase: CreateShipmentRequestBase{IsReturn: &isReturn, SenderAddressID: "merchant-1"}, RecipientAddress: recipient}, "senderAddressID", "recipientAddress"},
		{"inline-id", CreateShipmentWithRecipientID{CreateShipmentRequestBase: CreateShipmentRequestBase{IsReturn: &isReturn, SenderAddress: &sender}, RecipientAddressID: "customer-1"}, "senderAddress", "recipientAddressID"},
		{"inline-inline", CreateShipmentWithRecipientAddress{CreateShipmentRequestBase: CreateShipmentRequestBase{IsReturn: &isReturn, SenderAddress: &sender}, RecipientAddress: recipient}, "senderAddress", "recipientAddress"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := NewClient("test")
			c.BaseURL = "https://example.test"
			c.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
				var body map[string]any
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Fatal(err)
				}
				if r.Method != "POST" || r.URL.Path != "/shipments" || body["isReturn"] != true {
					t.Fatalf("unexpected request: %s %s %v", r.Method, r.URL.Path, body)
				}
				if tc.senderKey != "" {
					if _, ok := body[tc.senderKey]; !ok {
						t.Fatalf("missing sender selection: %v", body)
					}
				}
				if _, ok := body[tc.recipientKey]; !ok {
					t.Fatalf("missing recipient selection: %v", body)
				}
				for _, key := range []string{"senderAddressID", "senderAddress", "recipientAddressID", "recipientAddress"} {
					if key != tc.senderKey && key != tc.recipientKey {
						if _, ok := body[key]; ok {
							t.Fatalf("unexpected address field %s: %v", key, body)
						}
					}
				}
				return jsonResp(200, map[string]any{"result": true, "data": map[string]any{"id": "incoming-1"}}), nil
			})}
			shipment, err := c.CreateShipmentTyped(context.Background(), tc.body)
			if err != nil || shipment.ID != "incoming-1" {
				t.Fatalf("unexpected shipment: %v, %v", shipment, err)
			}
		})
	}
}

func TestNewShipmentFlowsRequireRecipientAndAllowDefaultSender(t *testing.T) {
	c := NewClient("test")
	invalid := []map[string]any{
		{"senderAddressID": "merchant-1", "senderAddress": map[string]any{"address1": "A"}, "recipientAddressID": "customer-1"},
		{"senderAddressID": "merchant-1"},
		{"senderAddressID": "merchant-1", "recipientAddressID": "customer-1", "recipientAddress": map[string]any{"address1": "B"}},
	}
	for _, body := range invalid {
		if _, err := c.CreateShipment(context.Background(), body); err == nil {
			t.Fatalf("CreateShipment accepted invalid addresses: %v", body)
		}
		if _, err := c.CreateTransaction(context.Background(), map[string]any{"shipment": body}); err == nil {
			t.Fatalf("CreateTransaction accepted invalid addresses: %v", body)
		}
	}
}

func TestAcceptOffer(t *testing.T) {
	c := NewClient("test")
	c.BaseURL = "https://example.test"
	c.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		if ua := r.Header.Get("User-Agent"); ua != DefaultUserAgent {
			t.Fatalf("expected User-Agent=%q, got %q", DefaultUserAgent, ua)
		}
		if r.Method == "POST" && r.URL.Path == "/transactions" {
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body["offerID"] != "offer-123" {
				t.Fatalf("unexpected offerID: %v", body["offerID"])
			}
			return jsonResp(200, map[string]any{
				"result": true,
				"data":   map[string]any{"id": "tx1", "offerID": "offer-123"},
			}), nil
		}
		return jsonResp(404, map[string]any{}), nil
	})}
	tx, err := c.AcceptOffer(context.Background(), "offer-123")
	if err != nil {
		t.Fatal(err)
	}
	if tx.ID != "tx1" {
		t.Fatalf("unexpected id: %s", tx.ID)
	}
}

func TestCreateReturnShipment_UsesPostAndDefaults(t *testing.T) {
	c := NewClient("test")
	c.BaseURL = "https://example.test"
	c.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		if ua := r.Header.Get("User-Agent"); ua != DefaultUserAgent {
			t.Fatalf("expected User-Agent=%q, got %q", DefaultUserAgent, ua)
		}
		if r.Method != "POST" {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/shipments/shp-1" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}

		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}

		if body["isReturn"] != true {
			t.Fatalf("expected isReturn=true, got %v", body["isReturn"])
		}
		if body["willAccept"] != false {
			t.Fatalf("expected willAccept=false, got %v", body["willAccept"])
		}

		// json.Decoder decodes numbers as float64 by default
		if body["count"] != float64(1) {
			t.Fatalf("expected count=1, got %v", body["count"])
		}

		return jsonResp(200, map[string]any{
			"result": true,
			"data":   map[string]any{"id": "ret-1"},
		}), nil
	})}

	ret, err := c.CreateReturnShipment(context.Background(), "shp-1", ReturnShipmentRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if ret.ID != "ret-1" {
		t.Fatalf("unexpected id: %s", ret.ID)
	}
}

func TestReturnFlowsPreserveCustomerSenderAddress(t *testing.T) {
	for _, purchase := range []bool{false, true} {
		c := NewClient("test")
		calls := 0
		c.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
			calls++
			if r.Method != "POST" || r.URL.Path != "/api/v1/shipments/original-1" {
				t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			customer, ok := body["senderAddress"].(map[string]any)
			if !ok || customer["name"] != "Customer" || customer["address1"] != "Pickup address" {
				t.Fatalf("customer senderAddress changed: %v", body)
			}
			if body["recipientAddress"] != nil || body["recipientAddressID"] != nil {
				t.Fatalf("return address was swapped in the SDK: %v", body)
			}
			if body["isReturn"] != true || body["willAccept"] != purchase {
				t.Fatalf("unexpected return flags: %v", body)
			}
			return jsonResp(200, map[string]any{"result": true, "data": map[string]any{"id": "return-1"}}), nil
		})}
		request := ReturnShipmentRequest{SenderAddress: &Address{Name: "Customer", Address1: "Pickup address"}}
		var err error
		if purchase {
			_, err = c.CreateReturnTransaction(context.Background(), "original-1", request)
		} else {
			_, err = c.CreateReturnShipment(context.Background(), "original-1", request)
		}
		if err != nil || calls != 1 {
			t.Fatalf("purchase=%t: calls=%d, err=%v", purchase, calls, err)
		}
	}
}

func TestCreateReturnShipment_WithWillAccept_ReturnsError(t *testing.T) {
	c := NewClient("test")
	if _, err := c.CreateReturnShipment(context.Background(), "shp-1", ReturnShipmentRequest{WillAccept: true}); err == nil {
		t.Fatal("expected error when WillAccept=true")
	}
}

func ptrInt(v int) *int { return &v }

func TestShipmentBareListAndOrderItems(t *testing.T) {
	c := NewClient("test")
	c.HTTP.Transport = roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		return jsonResp(200, []any{map[string]any{"id": "s", "order": map[string]any{"itemIDs": []string{"item-1"}}}}), nil
	})
	page, err := c.ListShipments(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Data) != 1 || page.Data[0].Order == nil || len(page.Data[0].Order.ItemIDs) != 1 || page.Data[0].Order.ItemIDs[0] != "item-1" {
		t.Fatalf("unexpected page: %+v", page)
	}
}

func TestGetBalanceKeepsDebtAndChecksErrors(t *testing.T) {
	c := NewClient("test")
	body := map[string]any{"result": true, "additionalMessage": "Success", "data": "150.75", "debt": "36.20"}
	c.HTTP.Transport = roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		return jsonResp(200, body), nil
	})
	b, err := c.GetBalance(context.Background(), "org")
	if err != nil || !b.Result || b.Data != "150.75" || b.Debt != "36.20" {
		t.Fatalf("balance=%+v err=%v", b, err)
	}
	body["result"] = false
	if _, err := c.GetBalance(context.Background(), "org"); err == nil {
		t.Fatal("expected API error")
	}
}

func TestWaitForOffers(t *testing.T) {
	c := NewClient("test")
	var offers *OfferList
	calls := 0
	c.HTTP.Transport = roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if calls == 2 {
			offers = &OfferList{PercentageCompleted: 50, Cheapest: &Offer{ID: "cheap"}}
		}
		return jsonResp(200, map[string]any{"data": map[string]any{"offers": offers}}), nil
	})
	out, err := c.WaitForOffers(context.Background(), "s", time.Millisecond, time.Second)
	cheapest, _ := out["cheapest"].(*Offer)
	if err != nil || calls != 2 || cheapest == nil || cheapest.ID != "cheap" {
		t.Fatalf("calls=%d offers=%+v err=%v", calls, out, err)
	}
	offers = &OfferList{PercentageCompleted: 100}
	out, err = c.WaitForOffers(context.Background(), "s", time.Millisecond, time.Second)
	if err != nil || out["percentageCompleted"] != float64(100) || out["cheapest"] != nil {
		t.Fatalf("offers=%+v err=%v", out, err)
	}
	offers = nil
	_, err = c.WaitForOffers(context.Background(), "s", time.Second, 10*time.Millisecond)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("timeout: %v", err)
	}
}

func TestPackageMeasurementsAreStrings(t *testing.T) {
	c := NewClient("test")
	body := map[string]any{"recipientAddressID": "r", "length": 1.25, "height": 8, "width": "5.00", "weight": 0.75}
	c.HTTP.Transport = roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		var sent map[string]any
		if err := json.NewDecoder(r.Body).Decode(&sent); err != nil {
			t.Fatal(err)
		}
		if sent["length"] != "1.25" || sent["height"] != "8" || sent["width"] != "5.00" || sent["weight"] != "0.75" {
			t.Fatalf("%s sent %+v", r.Method, sent)
		}
		return jsonResp(200, map[string]any{"data": map[string]string{"id": "s"}}), nil
	})
	if _, err := c.CreateShipment(context.Background(), body); err != nil {
		t.Fatal(err)
	}
	if _, err := c.UpdatePackage(context.Background(), "s", body); err != nil {
		t.Fatal(err)
	}
	if body["weight"] != 0.75 {
		t.Fatal("input was mutated")
	}
}

func TestRetryOnlyReads(t *testing.T) {
	c := NewClient("test")
	calls := 0
	c.HTTP.Transport = roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if calls == 1 {
			return jsonResp(503, map[string]any{}), nil
		}
		return jsonResp(200, map[string]any{"data": map[string]string{"id": "s"}}), nil
	})
	if _, err := c.AcceptOffer(context.Background(), "offer"); err == nil || calls != 1 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
	calls = 0
	if _, err := c.GetShipment(context.Background(), "s"); err != nil || calls != 2 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}
