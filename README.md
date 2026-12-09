# Geliver Go SDK

[![Go Reference](https://pkg.go.dev/badge/github.com/GeliverApp/geliver-go.svg)](https://pkg.go.dev/github.com/GeliverApp/geliver-go)

Geliver Go SDK — Geliver Kargo Pazaryeri (Shipping Marketplace) API için resmi Golang istemcisi.
Türkiye’nin e‑ticaret gönderim altyapısı için kolay kargo entegrasyonu sağlar.

• Dokümantasyon (TR/EN): https://docs.geliver.io
• Değişiklik geçmişi: `CHANGELOG.md`

---

## İçindekiler

- Kurulum
- Hızlı Başlangıç
- Türkçe Akış (TR)
- Örnekler
- Coğrafi, Sağlayıcı, Şablonlar
- Notlar ve İpuçları (TR)

## Kurulum

Requires Go 1.21+.

```bash
go get github.com/GeliverApp/geliver-go@latest
```

İçe aktarma:

```go
import g "github.com/GeliverApp/geliver-go/pkg/geliver"
```

## Akış (TR)

1. Geliver Kargo API tokenı alın: https://app.geliver.io/apitokens
2. Gönderici adresi oluşturun (`CreateSenderAddress`).
3. Gönderi oluşturun; alıcıyı ID ile ya da adres nesnesi ile verin (`CreateShipmentTyped`).
4. Teklifleri bekleyip kabul edin (`AcceptOffer`).
5. Barkod, takip numarası ve etiket URL’leri Transaction içindeki Shipment’tan alın.
6. Test ortamında her `GET /shipments` isteği kargo durumunu bir adım ilerletir; prod’da webhookları kurun.
7. Etiketleri indirin (teklif kabulünden sonra Transaction içindeki URL'lerden indirin).
8. İadeyi oluşturup etiketi henüz satın almamak için `CreateReturnShipment`; iadeyi oluşturup etiketi hemen satın almak için `CreateReturnTransaction` kullanın.

### Gönderi adresi seçimi

Yeni gönderide alıcı için `RecipientAddressID` veya satır içi `RecipientAddress` alanlarından birini verin. Gönderici için `SenderAddressID` veya `SenderAddress` kullanabilirsiniz; ikisini de vermezseniz backend kurumun varsayılan gönderici adresini kullanır. Bu kural normal ve iade dahil tüm yeni gönderilerde ve tek adım etiket satın alma akışında geçerlidir. Alıcı ID'si için `CreateShipmentWithRecipientID`, satır içi alıcı için `CreateShipmentWithRecipientAddress` kullanın.

## Hızlı Başlangıç

API token’ının bağlı olduğu organizasyonu `org, err := c.GetCurrentOrganization(ctx)` ile alabilirsiniz. Çağrı başarılıysa `org.OrganizationID` organizasyonun kimliğidir. Varsayılan gönderici adresi tanımlı değilse `org.DefaultSenderAddressID` değeri `nil` olur.

```go
package main

import (
    "context"
    "errors"
    "os"
    g "github.com/GeliverApp/geliver-go/pkg/geliver"
)

func example(ctx context.Context) error {
    c := g.NewClient("YOUR_TOKEN")

    // Gönderici adresi oluşturulur. Her gönderici adresi için tek seferlik yapılır. Oluşan gönderici adres ID'sini saklayıp tekrar kullanılır.
    sender, _ := c.CreateSenderAddress(ctx, g.CreateAddressRequest{
        Name: "ACME",
        Email: "ops@acme.test",
        Phone: "+905051234567",
        Address1: "Hasan Mahallesi",
        CountryCode: "TR",
        CityName: "Istanbul",
        CityCode: "34",
        DistrictName: "Esenyurt",
        Zip: ptrs("34020"),
    })

    // Paket boyutları ve ağırlık (istek alanları string pointer olmalıdır)
    length, width, height, weight := "10.0", "10.0", "10.0", "1.0"
    distanceUnit := "cm"
    massUnit := "kg"

    // Alıcı adres bilgileri ile gönderi oluşturulur.
    s, _ := c.CreateShipmentWithRecipientAddress(ctx, g.CreateShipmentWithRecipientAddress{
        CreateShipmentRequestBase: g.CreateShipmentRequestBase{
            SenderAddressID: sender.ID,
            Length:         &length,
            Width:          &width,
            Height:         &height,
            DistanceUnit:   &distanceUnit,
            Weight:         &weight,
            MassUnit:       &massUnit,
            // Normal akış: Kapıda ödeme varsayılan olarak yoktur;
            // ProductPaymentOnDelivery alanını true yaparsanız kapıda ödeme olur.
            ProductPaymentOnDelivery: ptrb(false),
            // Test modu sadece deneme amaçlıdır; canlı ortamda bu alanı set etmeyin.
            Test: ptrb(true),
            Order: &g.OrderRequest{
                OrderNumber: "WEB-12345",
                // SourceIdentifier alanına mağazanızın tam adresini (ör. https://magazam.com) gönderin.
                SourceIdentifier: &[]string{"https://magazam.com"}[0],
                TotalAmount: &[]string{"150"}[0],
                TotalAmountCurrency: &[]string{"TRY"}[0],
            },
        },
        RecipientAddress: g.Address{
            Name: "John Doe",
            Phone: "+905051234568",
            Address1: "Atatürk Mahallesi",
            CountryCode: "TR",
            CityName: "Istanbul",
            CityCode: "34",
            DistrictName: "Esenyurt",
        },
    })

    // Teklifler create yanıtındaki offers alanında gelir
    offers := s.Offers
    if offers.Cheapest == nil {
        return errors.New("offers not ready yet; GET /shipments ile tekrar deneyin")
    }

    tx, err := c.AcceptOffer(ctx, offers.Cheapest.ID)
    if err != nil {
        return err
    }

    // Etiketler teklif kabulünden (Transaction) sonra üretilir; kabulün ardından URL'lerden indirebilirsiniz de. URL'lere her shipment nesnesinin içinden ulaşılır.
    _ = tx
    return nil
}
```

> Alternatif: Uygun olduğunda sunucuda kayıtlı `recipientAddressID` alanını kullanabilirsiniz.

## Referans gönderi olmadan kargo bana gelecek

Yeni gönderi için `IsReturn: &isReturn` kullanın. İadede `RecipientAddress` müşterinin kargonun alınacağı adresidir; `SenderAddress` sizin teslim adresinizdir. Backend taşıyıcı için yönü ters çevirir. Aşağıdaki örnek sizin için varsayılan gönderici adresini kullanır ve test gönderisi oluşturur.

```go
isReturn, isTest := true, true
req := g.CreateShipmentWithRecipientAddress{
    CreateShipmentRequestBase: g.CreateShipmentRequestBase{
        IsReturn: &isReturn, Test: &isTest,
    },
    RecipientAddress: g.Address{
        Name: "Müşteri Adı", Email: "customer@example.com", Phone: "+905051234567",
        Address1: "Örnek Mahallesi 1", CountryCode: "TR", CityCode: "34", DistrictName: "Kadıköy", Zip: "34000",
    },
}
shipment, err := c.CreateShipmentWithRecipientAddress(ctx, req)
```

Paket ölçüleriyle birlikte çalıştırılabilir örnek: `GELIVER_TOKEN=... go run ./examples/incomingshipment`. Etiketi satın almak için teklif kabul akışını kullanın.

## Var olan gönderiye bağlı iade oluşturun

```go
retReq := g.ReturnShipmentRequest{}
ret, _ := c.CreateReturnShipment(ctx, s.ID, retReq)
fmt.Println(ret.ID)
```

Not:

- `CreateReturnShipment(...)` iadeyi oluşturur, etiketi satın almaz ve `Shipment` döner.
- Etiketi daha sonra satın almak isterseniz, teklif hazır olduğunda normal satın alma akışını `AcceptOffer(...)` ile kullanabilirsiniz.
- `ProviderServiceCode` yalnızca etiketi hemen satın alan iade akışında kullanılır; verilmezse orijinal gönderinin taşıyıcısı seçilir. Etiketi satın almadan iade oluştururken bu alan dikkate alınmaz.
- İade müşteriden orijinal göndericiye gider. `SenderAddress` ile müşterinin kargonun alınacağı adresini değiştirebilirsiniz; verilmezse orijinal alıcı adresi kullanılır. Adresleri SDK tarafında ters çevirmeyin. Bu referanslı iade endpoint’i yalnızca inline `senderAddress` kabul eder; yeni gönderi oluşturmadaki `recipientAddress`, `recipientAddressID` ve `senderAddressID` seçenekleri burada geçerli değildir.
- `Count` alanı opsiyoneldir (varsayılan `1`). Bu fonksiyon “tek shipment için tek iade” akışı içindir; genelde `1` kullanılmalıdır.

İadeyi oluşturup etiketi hemen satın almak için:

```go
provider := "SURAT_STANDART"
txReq := g.ReturnShipmentRequest{
    ProviderServiceCode: &provider,
}
tx, _ := c.CreateReturnTransaction(ctx, s.ID, txReq)
fmt.Println(tx.ID) // transaction id
fmt.Println(tx.Shipment.ID) // return shipment id, API döndürüyorsa
```

- `CreateReturnTransaction(...)` iadeyi oluşturur, etiketi hemen satın alır ve `Transaction` döner.

## Webhooklar

Webhook oluşturma yanıtındaki `data.secret` yalnızca bir kez döner. Bu değeri alıcıda `GELIVER_WEBHOOK_SECRET` olarak saklayın. JSON'u ayrıştırmadan önce ham gövdeyi doğrulayın. SDK, `X-Geliver-Timestamp`, `X-Geliver-Delivery-Id` ve `X-Geliver-Signature` başlıklarıyla HMAC-SHA256 imzasını ve ±5 dakikalık zaman aralığını kontrol eder.

İmzalanan veri, UTF-8 olarak kodlanmış `timestamp + "." + deliveryID + "."` öneki ile ham gövde baytlarının birleşimidir. Anahtar `data.secret` metninin UTF-8 baytlarıdır. Backend sonucu `v1=<hex>` biçiminde gönderir. Geçersiz imzayı 401 ile reddedin. İmzasız eski bir aboneliği imzalı kullanmak için yeniden oluşturun.

**Tekrar teslimat (idempotency).** Backend bir teslimatı yeniden denerken aynı ID'yi kullanır. İmzayı doğruladıktan sonra aşağıdaki PostgreSQL sorgusunu iş değişikliğiyle aynı transaction içinde çalıştırın. `webhook_receipts.delivery_id` alanı `text PRIMARY KEY` olmalıdır.

```sql
INSERT INTO webhook_receipts (delivery_id) VALUES ($1)
ON CONFLICT (delivery_id) DO NOTHING
RETURNING delivery_id;
```

Satır dönerse iş değişikliğini uygulayıp commit edin. Satır dönmezse teslimat daha önce işlenmiştir. Her iki durumda da başarılı işlemden sonra 2xx dönün. Geçici bir hata olursa rollback yapıp 5xx dönün ki aynı teslimat tekrar işlenebilsin.

```go
if !geliver.VerifyWebhookSignature(body, r.Header, secret) {
    http.Error(w, "invalid signature", http.StatusUnauthorized)
    return
}
deliveryID := r.Header.Get("X-Geliver-Delivery-Id")
```

[Webhook alıcısı örneği](examples/webhook_server/main.go)

Kayıtlı aboneliğe imzalı test göndermek için `client.TestWebhookByID(ctx, webhookID)` çağrısını kullanın. Yalnızca tür ve URL ile yapılan test imzasız gönderilir.

## Alıcı ID'si ile oluşturma (recipientAddressID)

```go
// Alıcı adresini sunucuda oluşturun ve IDyi alın
recipient, _ := c.CreateRecipientAddress(ctx, g.CreateAddressRequest{
    Name: "John Doe", Email: "john@example.com",
    Address1: "Atatürk Mahallesi", CountryCode: "TR", CityName: "Istanbul", CityCode: "34",
    DistrictName: "Kadıköy",
})

// Ardından recipientAddressID ile gönderi oluşturun (typed istek)
length2, width2, height2, weight2 := "10.0", "10.0", "10.0", "1.0"
distanceUnit2 := "cm"
massUnit2 := "kg"
req := g.CreateShipmentWithRecipientID{
    CreateShipmentRequestBase: g.CreateShipmentRequestBase{
        SenderAddressID: sender.ID,
        Length:       &length2,
        Width:        &width2,
        Height:       &height2,
        DistanceUnit: &distanceUnit2,
        Weight:       &weight2,
        MassUnit:     &massUnit2,
        Test: ptrb(true),
    },
    RecipientAddressID: recipient.ID,
}
s2, _ := c.CreateShipmentWithRecipientID(ctx, req)
_ = s2
```

// Aşağıdaki akışlar "Ek Akışlar" bölümünde detaylandırılmıştır: listele, getir, güncelle, iptal, klonla.

## Örnekler

- Full flow: `examples/fullflow` (go/examples/fullflow/main.go)
- Operasyonel akışlar (Listele/Getir/Güncelle/Klonla/İptal): `examples/ops` (go/examples/ops/main.go)
- İade oluştur, etiketi sonra satın al: `examples/returnshipment` (go/examples/returnshipment/main.go)
- İade oluştur, etiketi hemen satın al: `examples/returntransaction` (go/examples/returntransaction/main.go)
- Tek aşamada gönderi (Create Transaction): `examples/onestep` (go/examples/onestep/main.go)
- Kapıda ödeme: `examples/pod` (go/examples/pod/main.go)
- Kendi anlaşmanızla etiket satın alma: `examples/ownagreement` (go/examples/ownagreement/main.go)
- Minimal webhook handler: `examples/webhook_server`
- Modeller: `pkg/geliver/models.go` (OpenAPI’den üretilmiştir)

İade örnekleri mevcut ve iade edilebilir bir shipment ID bekler. ID'yi `GELIVER_RETURN_SHIPMENT_ID` ile veya ilk komut satırı argümanı olarak verebilirsiniz.

## Coğrafi, Sağlayıcı, Şablonlar

Geo (şehir/ilçe):

```go
cities, _ := c.ListCities(ctx, "TR")
districts, _ := c.ListDistricts(ctx, "TR", "34")
```

Kendi Kargo Anlaşmanız:

```go
acc, _ := c.CreateProviderAccount(ctx, g.ProviderAccountRequest{
    Username: "user",
    Password: "pass",
    Name:     "My Account",
    ProviderCode: "SURAT",
    Version: 1,
    IsActive: true,
    IsPublic: false,
    Sharable: false,
    IsDynamicPrice: false,
})
list, _ := c.ListProviderAccounts(ctx)
_, _ = c.DeleteProviderAccount(ctx, acc.ID, ptrb(true))
```

## Kargo şablonları:

```go
tpl, _ := c.CreateParcelTemplate(ctx, g.CreateParcelTemplateRequest{
    Name:         "Small Box",
    DistanceUnit: "cm",
    MassUnit:     "kg",
    Height:       "4",
    Length:       "4",
    Weight:       "1",
    Width:        "4",
})
tpls, _ := c.ListParcelTemplates(ctx)
_, _ = c.DeleteParcelTemplate(ctx, tpl.ID)
```

---

## Notlar ve İpuçları (TR)

- İstek tarafında `length`, `width`, `height`, `weight` alanları `*string` (ör. `"10.0"`) olarak gönderilmelidir; `json:",string"` kullanmayın.
- API bazı ondalık değerleri response tarafında string olarak döndürebilir; gerekirse modellerde uygun tiplere map edilir.
- Test ortamında her `GET /shipments` çağrısı durumu bir adım ilerletir; prod için webhookları kurun.
- Test modunu yalnızca denemeler için `Test: ptrb(true)` ile açın; canlı gönderilerde bu alanı set etmeyin.
- Takip numarası ile takip URL'si bazı kargo firmalarında teklif kabulünün hemen ardından oluşmayabilir. Paketi kargo şubesine teslim ettiğinizde veya kargo sizden teslim aldığında bu alanlar tamamlanır. Webhooklar ile değerleri otomatik çekebilir ya da teslimden sonra `shipment` GET isteği yaparak güncel bilgileri alabilirsiniz.

- Şehir/ilçe verileri için API’yi kullanın:

```go
_, _ = c.ListCities(ctx, "TR")
_, _ = c.ListDistricts(ctx, "TR", "34")
```

[![Geliver](https://geliver.io/geliverlogo.png)](https://geliver.io/)

Etiketler: go, golang, sdk, api-client, geliver, kargo, kargo-pazaryeri, shipping, e-commerce, turkey

---

## Ek Akışlar

- Tek aşamada gönderi oluşturma: https://docs.geliver.io/docs/shipments_and_transaction/create_shipment/

  İsteğe bağlı olarak `ProviderServiceCode` alanını vererek sadece o hizmet için teklif üretirsiniz; ardından gelen `offers.cheapest` ile etiketi satın alın.

```go
// Tek aşama (Create Transaction): gönderi bilgileriniz ile /transactions çağrılır, teklif seçimi/accept offer yapılmaz.
prov := "SURAT_STANDART"
reqTx := g.CreateShipmentWithRecipientAddress{
    CreateShipmentRequestBase: g.CreateShipmentRequestBase{
        SenderAddressID: sender.ID,
        Length: &length, Width: &width, Height: &height, DistanceUnit: &distanceUnit,
        Weight: &weight, MassUnit: &massUnit,
        Test: ptrb(true),
        ProviderServiceCode: &prov,
    },
    RecipientAddress: g.Address{ /* ... */ },
}
trx, _ := c.CreateTransactionWithRecipientAddress(ctx, reqTx)
_ = trx
```

Örnek: go/examples/onestep/main.go

- Kapıda ödeme (Payment on Delivery): https://docs.geliver.io/docs/shipments_and_transaction/create_shipment/create_shipment_payment_on_delivery

```go
// Kapıda ödeme: order alanında toplam ve para birimi zorunludur.
provPod := "PTT_KAPIDA_ODEME"
pod := true
total := "150"; currency := "TRY"
order := g.OrderRequest{ OrderNumber: "ABC12333322", TotalAmount: &total, TotalAmountCurrency: &currency }
reqPod := g.CreateShipmentWithRecipientAddress{
    CreateShipmentRequestBase: g.CreateShipmentRequestBase{
        SenderAddressID: sender.ID,
        Length: &length, Width: &width, Height: &height, DistanceUnit: &distanceUnit,
        Weight: &weight, MassUnit: &massUnit,
        ProviderServiceCode: &provPod,
        ProductPaymentOnDelivery: &pod,
        Order: &order,
    },
    RecipientAddress: g.Address{ /* ... */ },
}
_, _ = c.CreateTransactionWithRecipientAddress(ctx, reqPod)
```

Örnek: go/examples/pod/main.go

- Kendi anlaşmanızla etiket satın alma (provider ile): https://docs.geliver.io/docs/shipments_and_transaction/create_shipment/create_shipment_provider

```go
// Kendi anlaşmanızla satın alma: providerAccountID alanını da gönderin.
prov2 := "SURAT_STANDART"
accID := "YOUR_PROVIDER_ACCOUNT_ID"
reqProv := g.CreateShipmentWithRecipientAddress{
    CreateShipmentRequestBase: g.CreateShipmentRequestBase{
        SenderAddressID: sender.ID,
        Length: &length, Width: &width, Height: &height, DistanceUnit: &distanceUnit,
        Weight: &weight, MassUnit: &massUnit,
        ProviderServiceCode: &prov2,
        ProviderAccountID: &accID,
    },
    RecipientAddress: g.Address{ /* ... */ },
}
trx2, _ := c.CreateTransactionWithRecipientAddress(ctx, reqProv)
_ = trx2
```

Örnek: go/examples/ownagreement/main.go

### Gönderi Listeleme, Getir, Güncelle, İptal, Klonla

- Listeleme (docs): https://docs.geliver.io/docs/shipments_and_transaction/get_all_shipments
- Gönderi getir (docs): https://docs.geliver.io/docs/shipments_and_transaction/get_shipment
- Paket güncelle (docs): https://docs.geliver.io/docs/shipments_and_transaction/update_package_shipment
- Gönderi iptal (docs): https://docs.geliver.io/docs/shipments_and_transaction/cancel_shipment
- Gönderi klonla (docs): https://docs.geliver.io/docs/shipments_and_transaction/clone_shipment

```go
// Listeleme (sayfalandırma)
params := &g.ListParams{ Limit: &[]int{20}[0], Page: &[]int{1}[0] }
list, err := c.ListShipments(ctx, params)
if err != nil { return err }
for _, s := range list.Data {
    _ = s // s.ID, s.StatusCode, s.TrackingNumber, vs.
}

// Getir
sh, _ := c.GetShipment(ctx, "SHIPMENT_ID")
// Önemli alanlar: takip durumu ve kodları
// Detaylı kodlar: https://docs.geliver.io/docs/shipments_and_transaction/tracking_status_codes
if sh.TrackingStatus != nil {
    fmt.Println(sh.TrackingStatus.TrackingStatusCode, sh.TrackingStatus.TrackingSubStatusCode)
}

// Paket güncelle (eni, boyu, yüksekliği ve ağırlığı string olarak gönderin)
nLen, nWid, nHei, nWei := "12.0", "12.0", "10.0", "1.2"
upd := g.UpdatePackageRequest{ Length: &nLen, Width: &nWid, Height: &nHei, Weight: &nWei, DistanceUnit: &[]string{"cm"}[0], MassUnit: &[]string{"kg"}[0] }
sh2, _ := c.UpdatePackageTyped(ctx, sh.ID, upd)
_ = sh2

// İptal
_, _ = c.CancelShipment(ctx, sh.ID)

// Klonla
clone, _ := c.CloneShipment(ctx, sh.ID)
_ = clone
```

Listeleme parametreleri:
- Temel filtreler: `limit`, `page`, `sortBy`, `filter`, `startDate`, `endDate`, `statusFilter`
- Ek filtreler: `invoiceID`, `merchantCode`, `orderNumber`, `providerServiceCode`, `storeIdentifier`, `isReturned`
- `startDate` ve `endDate` ISO 8601 formatında gönderilir
- `statusFilter` değerleri: `CREATED`, `GOT_OFFERS`, `OFFER_ACCEPTED`, `TRACKING_CODE_CREATED`, `LABEL_PRINTED`, `SHIPPED`, `DELIVERED`, `CANCELED`, `RETURNED`, `RETURN_SHIPPED`, `FAILED`

Örnek: go/examples/ops/main.go

---

## Hatalar ve İstisnalar

- İstemci iki durumda hata döndürür: (1) HTTP 4xx/5xx, (2) JSON envelope `result == false`.
- Hata türü `*geliver.APIError` olup sunucu alanlarını taşır: `Code`, `Message`, `AdditionalMessage`, `Status`, `Body`.

```go
s, err := c.CreateShipmentWithRecipientAddress(ctx, req)
if err != nil {
    if ae, ok := err.(*geliver.APIError); ok {
        fmt.Println("code:", ae.Code)
        fmt.Println("message:", ae.Message)
        fmt.Println("additional:", ae.AdditionalMessage)
        fmt.Println("status:", ae.Status)
    }
    return err
}
```
