# Changelog

Bu dosya SDK'daki önemli değişiklikleri listeler.

This file documents notable changes in the SDK.

## Sürüm / Version

- Türkçe: Bu değişiklikler `1.5.1` sürümü için hazırlandı.
- English: These changes are prepared for version `1.5.1`.

## Türkçe

### 1.5.1

- Bakiye sorgusu hem bakiye hem de borç tutarını döndürür.
- Gönderi listesinde sayfalama bilgileri korunur. `Order.ItemIDs` artık `[]string` tipindedir. Paket ölçüleri metin olarak gönderilir.
- `WaitForOffers` boş teklif yanıtlarını bekler ve en ucuz teklif geldiğinde ya da işlem tamamlandığında döner. HTTP istemcisi yalnızca GET isteklerini otomatik tekrarlar.

### 1.5.0

- `PriceListParams` ölçülerini ve ağırlığı ondalık metin olarak verin. `ListAddresses` sayfa bilgilerini, `ListWebhooks` ise `[]Webhook` döndürür. `ProviderAccountRequest.IsC2C` eklendi.

### 1.4.0

- Ham istek gövdesi, teslimat kimliği ve zaman damgasıyla HMAC-SHA256 webhook imzası doğrulanabilir. Kayıtlı webhook kimliğiyle imzalı test teslimatı gönderilebilir.

### 1.3.0

- `GetCurrentOrganization(ctx)` API token’ına bağlı organizasyonun kimliğini ve varsa varsayılan gönderici adresinin kimliğini döndürür.

### 1.2.0

- Tüm yeni gönderilerde alıcı adresi zorunludur; gönderici adresi verilmezse kurumun varsayılan gönderici adresi kullanılır.
- `CreateShipmentTyped(...)` ile `IsReturn` ve gönderici/alıcı için bağımsız ID veya satır içi adres seçimi kullanılarak iade gönderisi oluşturulabilir.
- `examples/incomingshipment` eklendi.

### 1.1.0

#### Eklendi

- `CreateReturnTransaction(...)` ile iadeyi oluşturup etiketi hemen satın alma akışı eklendi.
- İki yeni iade örneği eklendi:
  - `examples/returnshipment`
  - `examples/returntransaction`

#### Değişti

- `CreateReturnShipment(...)` artık shipment-only iade akışıdır ve etiketi satın almaz.
- İade dokümanı iki akışı ayrı anlatır.
- README örnekleri, etiketin daha sonra `AcceptOffer(...)` ile satın alınabileceğini açıklar.

## English

### 1.5.1

- Organization balance requests return both balance and debt.
- Shipment lists retain pagination. `Order.ItemIDs` now uses `[]string`. Package measurements are sent as strings.
- `WaitForOffers` handles pending offers and returns when the cheapest offer arrives or processing is complete. Automatic retries apply only to GET requests.

### 1.5.0

- Pass decimal strings for dimensions and weight in `PriceListParams`. `ListAddresses` preserves pagination, `ListWebhooks` returns `[]Webhook`, and `ProviderAccountRequest` accepts `IsC2C`.

### 1.4.0

- Verify HMAC-SHA256 webhook signatures over the raw request body, delivery ID and timestamp. Send a signed test delivery using the registered webhook ID.

### 1.3.0

- `GetCurrentOrganization(ctx)` returns the organization ID for the API token and the default sender address ID, if configured.

### 1.2.0

- All new shipments require a recipient address; the organization default sender address is used when no sender is provided.
- `CreateShipmentTyped(...)` supports independent returns with `IsReturn`; the backend reverses the delivery direction for carriers.
- Added `examples/incomingshipment`.

### 1.1.0

#### Added

- Added `CreateReturnTransaction(...)` for creating a return shipment and purchasing the label immediately.
- Added return examples for:
  - `examples/returnshipment`
  - `examples/returntransaction`

#### Changed

- `CreateReturnShipment(...)` now represents the shipment-only return flow and does not purchase the label.
- Return documentation now explains the two return flows separately.
- README examples now document that label purchase can be performed later with `AcceptOffer(...)`.
