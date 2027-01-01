# RevolutionAPI for Go

Version 1.1.0 • Go 1.21+ • Standard library only

[RevolutionAPI Documentation](https://api.revolutionpos.co.uk/docs) · [OpenAPI Contract](https://api.revolutionpos.co.uk/openapi.json)

## Get Started

Create a shop key with the **Read Products** permission under **Integrations → RevolutionAPI** in HQ. Supply it through `REVOLUTION_KEY` in the application environment. Keep it out of source control and logs. The example reads a page of real shop data and consumes one request.

```sh
go get github.com/GromfrogRyan/RevolutionAPI-Go@v1.1.0
```

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    revolution "github.com/GromfrogRyan/RevolutionAPI-Go"
)

func main() {
    client := revolution.New(os.Getenv("REVOLUTION_KEY"))
    page, err := client.ListProducts(context.Background(), 1)
    if err != nil { log.Fatal(err) }
    fmt.Printf("Page %d contains %d products\n", page.Page, len(page.Data))
}
```

From a checkout, use `go run ./examples/products` for the same request.

## Read Shop Data

Call `client.GetStatus(ctx)` to check the public service. It never sends credentials. `ListProducts(ctx, page)`, `ListSales(ctx, page)`, `ListTransactions(ctx, page)` and `ListRecipes(ctx, page)` need their matching shop permissions. Pages start at 1 and end at 100000. Read up to 50 rows from `Data` and increment the page while `More` is true. Restart a product import if the catalogue `Version` changes. Amounts are in pence. A nil `NetPence` means unknown.

## Submit an Event

A key with **Submit to Inbox** can send an inbox event. This example records a stock check. To advance an order, include a positive integer `data.order_id` and use the exact event type configured in both the key’s **Workflow Event Types** and the published workflow. Use a fresh ID per event and reuse it on retry. Keep secrets and personal data out of the payload.

```go
receipt, err := client.SubmitEvent(ctx, revolution.Event{
    ID: "stock-01", Type: "stock.checked",
    Data: map[string]any{"sku": "BREAD", "count": 12},
})
if err != nil { return err }
fmt.Println(receipt.Status) // received or duplicate
```

## Handle Failures

Requests use HTTPS, reject redirects and have a ten-second timeout. Use `NewWithTimeout(key, duration)` or a context deadline to adjust it. Check `var apiErr *revolution.APIError` with `errors.As(err, &apiErr)` for `StatusCode` and `RetryAfter`. Check permissions on 403 and wait for the suggested delay on 429. The SDK never schedules retries.

## Run Tests

`go test ./...` uses an in-memory HTTP transport with fictional records and keys.

## New Reads in v1.1.0

| Method | Endpoint | Permission |
| --- | --- | --- |
| `ListCustomers(ctx, page)` | `GET /v1/customers` | `customers` |
| `ListStockLevels(ctx, page)` | `GET /v1/stock` | `stock` |
| `ListOrders(ctx, page)` | `GET /v1/orders` | `orders` |
| `ListPromotions(ctx, page)` | `GET /v1/promotions` | `promotions` |

Ultimate includes these reads by default. Shop overrides still apply. Create a new scoped key for the permissions you need. Customers includes email and phone. Keep these values private. Orders return item summaries and an optional customer ID.

Stock requires RevolutionInventory. Null available units means no known cap. Check the sold-out flag for the smallest pack and restart paging if the catalogue version changes. Promotions require RevolutionPromotions. Check the effective dates and qualifying items. Percentage values are in basis points and monetary values are in pence.

[API reference and examples](https://api.revolutionpos.co.uk/docs) · [Postman collection](https://api.revolutionpos.co.uk/docs?download=postman)
