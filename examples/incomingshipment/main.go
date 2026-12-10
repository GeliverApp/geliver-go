package main

import (
	"context"
	"fmt"
	"os"

	"github.com/GeliverApp/geliver-go/v2/pkg/geliver"
)

func main() {
	token := os.Getenv("GELIVER_TOKEN")
	if token == "" {
		fmt.Println("Set GELIVER_TOKEN.")
		return
	}

	isReturn, isTest := true, true
	length, width, height, weight := "10", "10", "10", "1"
	distanceUnit, massUnit := "cm", "kg"
	c := geliver.NewClient(token)
	shipment, err := c.CreateShipmentWithRecipientAddress(context.Background(), geliver.CreateShipmentWithRecipientAddress{
		CreateShipmentRequestBase: geliver.CreateShipmentRequestBase{
			IsReturn: &isReturn,
			Test:     &isTest,
			Length:   &length, Width: &width, Height: &height, DistanceUnit: &distanceUnit,
			Weight: &weight, MassUnit: &massUnit,
		},
		RecipientAddress: geliver.Address{
			Name: "Müşteri Adı", Email: "customer@example.com", Phone: "+905051234567",
			Address1: "Örnek Mahallesi 1", CountryCode: "TR", CityCode: "34", DistrictName: "Kadıköy", Zip: "34000",
		},
	})
	if err != nil {
		fmt.Println("create shipment error:", err)
		return
	}
	fmt.Println("Gelecek gönderi:", shipment.ID)
}
