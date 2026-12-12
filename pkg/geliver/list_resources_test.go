package geliver

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestListAddressesPreservesPagination(t *testing.T) {
	c := NewClient("test")
	c.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Query().Get("isRecipientAddress") != "false" || r.URL.Query().Get("page") != "2" {
			t.Fatal(r.URL)
		}
		return jsonResp(200, map[string]any{
			"result": true, "limit": 1, "page": 2, "totalRows": 3, "totalPages": 3,
			"data": []map[string]any{{"id": "address-1", "districtID": 42}},
		}), nil
	})}
	recipient, page := false, 2
	addresses, err := c.ListAddresses(context.Background(), &recipient, nil, &page)
	if err != nil {
		t.Fatal(err)
	}
	if !addresses.Result || addresses.Limit != 1 || addresses.Page != 2 || addresses.TotalRows != 3 || addresses.TotalPages != 3 {
		t.Fatalf("unexpected pagination: %+v", addresses)
	}
	if len(addresses.Data) != 1 || addresses.Data[0].ID != "address-1" || addresses.Data[0].DistrictID != 42 {
		t.Fatalf("unexpected addresses: %+v", addresses.Data)
	}
}

func TestWebhookList(t *testing.T) {
	c := NewClient("test")
	c.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		return jsonResp(200, map[string]any{"result": true, "data": []map[string]string{{"id": "hook-1", "type": "TRACK_UPDATED"}}}), nil
	})}
	hooks, err := c.ListWebhooks(context.Background())
	if err != nil || len(hooks) != 1 || hooks[0].ID != "hook-1" || hooks[0].Type != "TRACK_UPDATED" {
		t.Fatalf("hooks = %+v, error = %v", hooks, err)
	}
}

func TestPriceQueryPreservesDecimalStrings(t *testing.T) {
	c := NewClient("test")
	c.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		query := r.URL.Query()
		if query.Get("weight") != "0.750" || query.Get("length") != "3.75" || query.Get("width") != "10.00001" || query.Get("height") != "1.5" {
			t.Fatalf("unexpected price query: %v", query)
		}
		return jsonResp(200, map[string]any{"result": true, "priceList": []any{}}), nil
	})}
	_, err := c.ListPrices(context.Background(), PriceListParams{ParamType: "parcel", Length: "3.75", Width: "10.00001", Height: "1.5", Weight: "0.750"})
	if err != nil {
		t.Fatal(err)
	}
}

func TestProviderAccountRequestIsC2C(t *testing.T) {
	for _, tt := range []struct {
		isC2C   bool
		version any
	}{{false, 1}, {true, "1"}} {
		c := NewClient("test")
		c.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
			var fields map[string]any
			if err := json.NewDecoder(r.Body).Decode(&fields); err != nil || fields["isC2C"] != tt.isC2C {
				t.Fatalf("request = %v, error = %v", fields, err)
			}
			return jsonResp(200, map[string]any{"result": true, "data": map[string]any{
				"id": "account", "version": tt.version, "isC2C": tt.isC2C,
			}}), nil
		})}
		account, err := c.CreateProviderAccount(context.Background(), ProviderAccountRequest{IsC2C: tt.isC2C})
		if err != nil || account.Version != 1 || account.IsC2C != tt.isC2C {
			t.Fatalf("account = %+v, error = %v", account, err)
		}
	}
}
