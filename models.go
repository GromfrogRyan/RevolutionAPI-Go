package revolution

import "encoding/json"

// Page holds up to 50 records. Version identifies the published catalogue for products and stock.
type Page[T any] struct {
	Data    []T    `json:"data"`
	Page    int    `json:"page"`
	More    bool   `json:"more"`
	Version *int64 `json:"version"`
}

type Status struct {
	Service string `json:"service"`
	Version int    `json:"version"`
}

type Product struct {
	ID             int64   `json:"id"`
	Name           string  `json:"name"`
	SKU            *string `json:"sku"`
	Revision       *int64  `json:"revision"`
	Barcode        *string `json:"barcode"`
	Classification *string `json:"classification"`
	PricePence     int64   `json:"price_pence"`
	VATBasisPoints *int64  `json:"vat_basis_points"`
}

type SaleLine struct {
	ID         int64   `json:"id"`
	Reference  *string `json:"reference"`
	SoldAt     *string `json:"sold_at"`
	SKU        string  `json:"sku"`
	Name       string  `json:"name"`
	Quantity   int64   `json:"quantity"`
	GrossPence int64   `json:"gross_pence"`
	NetPence   *int64  `json:"net_pence"`
}

type Transaction struct {
	ID         int64   `json:"id"`
	Reference  *string `json:"reference"`
	TotalPence int64   `json:"total_pence"`
	CreatedAt  *string `json:"created_at"`
	Method     string  `json:"method"`
	TipPence   int64   `json:"tip_pence"`
	State      string  `json:"state"`
}

type Customer struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	Email     *string `json:"email"`
	Phone     *string `json:"phone"`
	UpdatedAt *string `json:"updated_at"`
}

type StockLevel struct {
	ProductID      int64   `json:"product_id"`
	SKU            *string `json:"sku"`
	Name           string  `json:"name"`
	Tracked        bool    `json:"tracked"`
	AvailableUnits *int64  `json:"available_units"`
	MinimumUnits   int64   `json:"minimum_units"`
	OutOfStock     bool    `json:"out_of_stock"`
}

type OrderItem struct {
	ProductID *int64  `json:"product_id"`
	Name      *string `json:"name"`
	Quantity  *int64  `json:"quantity"`
}

type Order struct {
	ID         int64       `json:"id"`
	Reference  *string     `json:"reference"`
	Source     string      `json:"source"`
	State      string      `json:"state"`
	CustomerID *int64      `json:"customer_id"`
	TotalPence int64       `json:"total_pence"`
	CreatedAt  *string     `json:"created_at"`
	UpdatedAt  *string     `json:"updated_at"`
	Items      []OrderItem `json:"items"`
}

type Promotion struct {
	ID               int64   `json:"id"`
	Name             string  `json:"name"`
	Kind             string  `json:"kind"`
	Value            int64   `json:"value"`
	Minimum          int64   `json:"minimum"`
	ProductID        *int64  `json:"product_id"`
	ClassificationID *int64  `json:"classification_id"`
	SellingOption    *string `json:"selling_option"`
	StartsOn         *string `json:"starts_on"`
	EndsOn           *string `json:"ends_on"`
	Active           bool    `json:"active"`
	InEffect         bool    `json:"in_effect"`
	UpdatedAt        *string `json:"updated_at"`
}

type Recipe struct {
	ID          int64        `json:"id"`
	Name        string       `json:"name"`
	Revision    int64        `json:"revision"`
	UpdatedAt   *string      `json:"updated_at"`
	Ingredients []Ingredient `json:"ingredients"`
}

type Ingredient struct {
	RecipeID int64       `json:"recipe_id"`
	Name     string      `json:"name"`
	Quantity json.Number `json:"quantity"`
	Unit     string      `json:"unit"`
}

// Event.Data must encode a JSON object or array. Reuse ID on retries.
type Event struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Data any    `json:"data"`
}

// Receipt.Status is "received" for a new event or "duplicate" for a repeated ID.
type Receipt struct {
	Status string `json:"status"`
}
