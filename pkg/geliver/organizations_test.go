package geliver

import (
	"context"
	"net/http"
	"reflect"
	"testing"
)

func TestGetCurrentOrganization(t *testing.T) {
	senderID := "sender-1"
	for _, defaultSender := range []*string{&senderID, nil} {
		c := NewClient("test")
		c.HTTP = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
			if r.Method != "GET" || r.URL.RequestURI() != "/api/v1/organizations/me" || r.Header.Get("Authorization") != "Bearer test" {
				t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
			}
			return jsonResp(200, map[string]any{"result": true, "data": map[string]any{
				"organizationID": "org-1", "defaultSenderAddressID": defaultSender,
			}}), nil
		})}
		org, err := c.GetCurrentOrganization(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		want := &CurrentOrganization{OrganizationID: "org-1", DefaultSenderAddressID: defaultSender}
		if !reflect.DeepEqual(org, want) {
			t.Fatalf("got %+v, want %+v", org, want)
		}
	}
}
