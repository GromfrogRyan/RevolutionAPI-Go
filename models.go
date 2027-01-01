package revolution

import "encoding/json"

// Page holds up to 50 records. Version identifies the published catalogue for products and stock.
type Page[T any] struct {
	Data    []T    `json:"data"`
	Page    int    `json:"page"`
	More    bool   `json:"more"`
	Version *int64 `json:"version"`
	// RawData preserves all fields and nested arrays in the original data array.
	RawData json.RawMessage `json:"-"`
}

// Record represents a single object. Version identifies the catalogue for products and stock.
type Record[T any] struct {
	Data    T      `json:"data"`
	Version *int64 `json:"version"`
	// RawData preserves the complete original data object, including any new fields.
	RawData json.RawMessage `json:"-"`
}

type Status struct {
	Service string `json:"service"`
	Version int    `json:"version"`
}

type Product struct {
	ID                int64             `json:"id"`
	Name              string            `json:"name"`
	SKU               *string           `json:"sku"`
	Revision          *int64            `json:"revision"`
	Barcode           *string           `json:"barcode"`
	Classification    *string           `json:"classification"`
	PricePence        int64             `json:"price_pence"`
	VATBasisPoints    *int64            `json:"vat_basis_points"`
	Description       *string           `json:"description"`
	ClassificationID  *int64            `json:"classification_id"`
	VATGroupID        *int64            `json:"vat_group_id"`
	Channels          []string          `json:"channels"`
	SellingOptions    []SellingOption   `json:"selling_options"`
	Modifiers         []ProductModifier `json:"modifiers"`
	PhotoIDs          []int64           `json:"photo_ids"`
	BundlePhotoID     *int64            `json:"bundle_photo_id"`
	ContainsAllergens *string           `json:"contains_allergens"`
	CrossContact      *string           `json:"cross_contact"`
	ContainsCodes     []string          `json:"contains_codes"`
	MayContainCodes   []string          `json:"may_contain_codes"`
}

type SaleLine struct {
	ID             int64   `json:"id"`
	Reference      *string `json:"reference"`
	SoldAt         *string `json:"sold_at"`
	SKU            string  `json:"sku"`
	Name           string  `json:"name"`
	Quantity       int64   `json:"quantity"`
	GrossPence     int64   `json:"gross_pence"`
	NetPence       *int64  `json:"net_pence"`
	OrderID        *int64  `json:"order_id"`
	ProductID      *int64  `json:"product_id"`
	Classification *string `json:"classification"`
	SellingUnit    *string `json:"selling_unit"`
	TotalUnits     *int64  `json:"total_units"`
	VATBasisPoints *int64  `json:"vat_basis_points"`
	Source         *string `json:"source"`
}

type Transaction struct {
	ID            int64   `json:"id"`
	Reference     *string `json:"reference"`
	TotalPence    int64   `json:"total_pence"`
	CreatedAt     *string `json:"created_at"`
	Method        string  `json:"method"`
	TipPence      int64   `json:"tip_pence"`
	State         string  `json:"state"`
	Source        *string `json:"source"`
	AmountPence   *int64  `json:"amount_pence"`
	ReceivedPence *int64  `json:"received_pence"`
	CashPence     *int64  `json:"cash_pence"`
	CardPence     *int64  `json:"card_pence"`
	UpdatedAt     *string `json:"updated_at"`
}

type Customer struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	Email     *string `json:"email"`
	Phone     *string `json:"phone"`
	UpdatedAt *string `json:"updated_at"`
	CreatedAt *string `json:"created_at"`
}

type StockLevel struct {
	ProductID         int64   `json:"product_id"`
	SKU               *string `json:"sku"`
	Name              string  `json:"name"`
	Tracked           bool    `json:"tracked"`
	AvailableUnits    *int64  `json:"available_units"`
	MinimumUnits      int64   `json:"minimum_units"`
	OutOfStock        bool    `json:"out_of_stock"`
	Barcode           *string `json:"barcode"`
	Classification    *string `json:"classification"`
	ClassificationID  *int64  `json:"classification_id"`
	LowStock          *bool   `json:"low_stock"`
	LowStockThreshold *int64  `json:"low_stock_threshold"`
}

type OrderItem struct {
	ProductID   *int64  `json:"product_id"`
	Name        *string `json:"name"`
	Quantity    *int64  `json:"quantity"`
	SKU         *string `json:"sku"`
	PricePence  *int64  `json:"price_pence"`
	LinePence   *int64  `json:"line_pence"`
	TotalUnits  *int64  `json:"total_units"`
	SellingUnit *string `json:"selling_unit"`
}

type Order struct {
	ID                 int64       `json:"id"`
	Reference          *string     `json:"reference"`
	Source             string      `json:"source"`
	State              string      `json:"state"`
	CustomerID         *int64      `json:"customer_id"`
	TotalPence         int64       `json:"total_pence"`
	CreatedAt          *string     `json:"created_at"`
	UpdatedAt          *string     `json:"updated_at"`
	Items              []OrderItem `json:"items"`
	CatalogueReleaseID *int64      `json:"catalogue_release_id"`
	ItemCount          *int64      `json:"item_count"`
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
	CreatedAt        *string `json:"created_at"`
	ShowOnMenu       *bool   `json:"show_on_menu"`
	ShowOnSignage    *bool   `json:"show_on_signage"`
	ShowOnMedia      *bool   `json:"show_on_media"`
	ShowOnShelf      *bool   `json:"show_on_shelf"`
}

type Recipe struct {
	ID          int64        `json:"id"`
	Name        string       `json:"name"`
	Revision    int64        `json:"revision"`
	UpdatedAt   *string      `json:"updated_at"`
	Ingredients []Ingredient `json:"ingredients"`
	CreatedAt   *string      `json:"created_at"`
	Method      *string      `json:"method"`
	YieldUnits  *int64       `json:"yield_units"`
}

type Ingredient struct {
	RecipeID     int64       `json:"recipe_id"`
	Name         string      `json:"name"`
	Quantity     json.Number `json:"quantity"`
	Unit         string      `json:"unit"`
	IngredientID *int64      `json:"ingredient_id"`
	Position     *int64      `json:"position"`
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

type SellingOption struct {
	Code       *string `json:"code"`
	Type       *string `json:"type"`
	Label      *string `json:"label"`
	Units      *int64  `json:"units"`
	PricePence *int64  `json:"price_pence"`
	ScanCode   *string `json:"scan_code"`
}

type ProductModifier struct {
	ID          *string         `json:"id"`
	Name        *string         `json:"name"`
	Kind        *string         `json:"kind"`
	Component   *string         `json:"component"`
	ChargePence *int64          `json:"charge_pence"`
	Allergens   []string        `json:"allergens"`
	Choice      *ModifierChoice `json:"choice"`
	Default     *bool           `json:"default"`
}

type ModifierChoice struct {
	Name *string `json:"name"`
	Min  *int64  `json:"min"`
	Max  *int64  `json:"max"`
}
