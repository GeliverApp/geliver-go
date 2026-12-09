package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"

	g "github.com/GeliverApp/geliver-go/pkg/geliver"
)

func main() {
	secret := os.Getenv("GELIVER_WEBHOOK_SECRET")
	if secret == "" {
		log.Fatal("Set GELIVER_WEBHOOK_SECRET to the subscription signing secret")
	}
	http.HandleFunc("/webhooks/geliver", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1024*1024))
		if err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}
		// Verify the signed bytes before decoding JSON.
		if !g.VerifyWebhookSignature(body, r.Header, secret) {
			http.Error(w, "invalid signature", http.StatusUnauthorized)
			return
		}
		deliveryID := r.Header.Get("X-Geliver-Delivery-Id")
		// Insert deliveryID under a unique key and apply the update in one DB transaction.
		// A committed duplicate gets 2xx. Roll back transient failures and return 5xx.
		var evt g.WebhookUpdateTrackingRequest
		if err := json.Unmarshal(body, &evt); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if evt.Event == "TRACK_UPDATED" {
			log.Printf("Tracking update: %s %s %s\n", deliveryID, evt.Shipment.TrackingURL, evt.Shipment.TrackingNumber)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	log.Println("listening :3000")
	log.Fatal(http.ListenAndServe(":3000", nil))
}
