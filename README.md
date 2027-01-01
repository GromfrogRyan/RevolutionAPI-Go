# RevolutionAPI for Go

Version 1.2.0 • Go 1.21+ • Standard library only

[RevolutionAPI Documentation](https://api.revolutionpos.co.uk/docs) · [OpenAPI Contract](https://api.revolutionpos.co.uk/openapi.json)

## Get Started

Create a shop key with the **Read Products** permission under **Integrations → RevolutionAPI** in HQ. Supply it through `REVOLUTION_KEY` in the application environment. Keep it out of source control and logs. The example reads a page of real shop data and consumes one request.

```sh
go get github.com/GromfrogRyan/RevolutionAPI-Go@v1.2.0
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

## Filter Lists and Read Single Records

Version 1.2.0 keeps existing list calls intact. Supply unencoded filter values as strings and pass the page separately. The SDK encodes the query. HQ validates the filters for each resource. Use `per_page` to request 1–50 rows. Keep filters unchanged while paging.

| List Path | Filtered List | Single Record | Permission |
| --- | --- | --- | --- |
| `/v1/products` | `ListProductsFiltered` | `GetProduct` | `products` |
| `/v1/sales` | `ListSalesFiltered` | `GetSale` | `sales` |
| `/v1/transactions` | `ListTransactionsFiltered` | `GetTransaction` | `transactions` |
| `/v1/recipes` | `ListRecipesFiltered` | `GetRecipe` | `recipes` |
| `/v1/customers` | `ListCustomersFiltered` | `GetCustomer` | `customers` |
| `/v1/stock` | `ListStockLevelsFiltered` | `GetStockLevel` | `stock` |
| `/v1/orders` | `ListOrdersFiltered` | `GetOrder` | `orders` |
| `/v1/promotions` | `ListPromotionsFiltered` | `GetPromotion` | `promotions` |

Each single read appends `/{id}` to the list path. Use a positive ID from that shop’s list. For stock use the **product ID**. A missing or inaccessible record returns HTTP 404. Read the typed `Data` field or use `RawData` to access the original JSON. `Version` is optional.

With the client above, try the following calls using your own SKU, classification and product ID. The stock call also requires **Read Stock**.

```go
ctx := context.Background()
drinks, err := client.ListProductsFiltered(ctx, 1, revolution.Filters{
    "q": "Flat White", "sku": "COFFEE-FW",
    "classification_id": "7", "min_price_pence": "200",
})
if err != nil { log.Fatal(err) }
soldOut, err := client.ListStockLevelsFiltered(ctx, 1, revolution.Filters{"out_of_stock": "true"})
if err != nil { log.Fatal(err) }
product, err := client.GetProduct(ctx, 42)
if err != nil { log.Fatal(err) }
fmt.Println(len(drinks.Data), len(soldOut.Data), product.Data.Name)
```

Product records can include selling options, modifier choices, photo IDs and allergen declarations. A missing or null allergen list means the declaration is unknown. Orders include item details. Products and stock carry the published catalogue version when available.

Ultimate includes customer, stock, order and promotion reads by default. Shop overrides still apply. Create a new scoped key for the permissions you need. Customer records include email and phone. Keep these values private. Orders return item summaries and an optional customer ID.

Stock requires RevolutionInventory. Null available units means no known cap. Check the sold-out flag for the smallest pack and restart paging if the catalogue version changes. Promotions require RevolutionPromotions. Check the effective dates and qualifying items. Percentage values are in basis points and monetary values are in pence.

[API reference and examples](https://api.revolutionpos.co.uk/docs) · [Postman collection](https://api.revolutionpos.co.uk/docs?download=postman)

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
