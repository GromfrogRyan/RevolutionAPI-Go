package revolution

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// transport intercepts all HTTP traffic before a network connection is opened.
type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func mock(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

func TestOperations(t *testing.T) {
	ctx := context.Background()
	c := New("mock-token")
	n := 0
	paths := []string{"/v1/status", "/v1/products?page=2", "/v1/sales?page=1", "/v1/transactions?page=100000", "/v1/recipes?page=1",
		"/v1/customers?page=1", "/v1/stock?page=1", "/v1/orders?page=1", "/v1/promotions?page=1", "/v1/webhooks", "/v1/webhooks"}
	bodies := []string{
		`{"service":"RevolutionAPI","version":1}`,
		`{"data":[{"id":1,"name":"Tea","price_pence":170}],"page":2,"more":true,"version":7}`,
		`{"data":[{"id":2,"reference":null,"sold_at":null,"sku":"TEA","name":"Tea","quantity":2,"gross_pence":340,"net_pence":null}],"page":1,"more":false}`,
		`{"data":[],"page":100000,"more":false}`,
		`{"data":[{"id":1,"name":"Tea","revision":2,"updated_at":null,"ingredients":[{"recipe_id":1,"name":"Tea","quantity":"1.00","unit":"g"},{"recipe_id":1,"name":"Water","quantity":250,"unit":"ml"}]}],"page":1,"more":false}`,
		`{"data":[{"id":32,"name":"Example Customer","email":"customer@example.com","phone":"+44 1632 960123","updated_at":"2026-10-08 10:21:00"}],"page":1,"more":false}`,
		`{"data":[{"product_id":24,"sku":"COFFEE-FW","name":"Flat White","tracked":true,"available_units":6,"minimum_units":1,"out_of_stock":false}],"page":1,"more":false,"version":7}`,
		`{"data":[{"id":88,"reference":"TR-0810-00010001","source":"pos","state":"ready","customer_id":32,"total_pence":490,"created_at":"2026-10-08 11:23:05","updated_at":"2026-10-08 11:25:00","items":[{"product_id":24,"name":"Flat White","quantity":2}]}],"page":1,"more":false}`,
		`{"data":[{"id":18,"name":"Autumn Coffee","kind":"percent","value":1250,"minimum":1,"product_id":24,"classification_id":null,"selling_option":null,"starts_on":"2026-10-01","ends_on":"2026-10-31","active":true,"in_effect":true,"updated_at":"2026-10-01 08:00:00"}],"page":1,"more":false}`,
		`{"status":"received"}`,
		`{"status":"duplicate"}`,
	}
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		path := paths[n]
		if r.URL.String() != "https://api.revolutionpos.co.uk"+path || r.Header.Get("Accept") != "application/json" {
			t.Fatal("unexpected request")
		}
		key := "Bearer mock-token"
		if path == "/v1/status" {
			key = ""
		}
		if r.Header.Get("Authorization") != key {
			t.Fatal("incorrect bearer handling")
		}
		status := 200
		if path == "/v1/webhooks" {
			if n == 9 {
				status = 202
			}
			raw, err := io.ReadAll(r.Body)
			if err != nil || r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" || string(raw) != `{"id":"batch:1","type":"stock.checked","data":{"count":12}}` {
				t.Fatal("invalid event")
			}
		} else if r.Method != "GET" {
			t.Fatal("expected GET")
		}
		n++
		return mock(status, bodies[n-1]), nil
	})
	if s, err := c.GetStatus(ctx); err != nil || s.Version != 1 {
		t.Fatal(s, err)
	}
	if p, err := c.ListProducts(ctx, 2); err != nil || len(p.Data) != 1 || p.Data[0].PricePence != 170 || !p.More || *p.Version != 7 {
		t.Fatal(p, err)
	}
	if s, err := c.ListSales(ctx, 1); err != nil || len(s.Data) != 1 || s.Data[0].NetPence != nil {
		t.Fatal(s, err)
	}
	if _, err := c.ListTransactions(ctx, 100000); err != nil {
		t.Fatal(err)
	}
	if r, err := c.ListRecipes(ctx, 1); err != nil || r.Data[0].Ingredients[0].Quantity.String() != "1.00" || r.Data[0].Ingredients[1].Quantity.String() != "250" {
		t.Fatal(r, err)
	}
	if r, err := c.ListCustomers(ctx, 1); err != nil || len(r.Data) != 1 || *r.Data[0].Email != "customer@example.com" {
		t.Fatal(r, err)
	}
	if r, err := c.ListStockLevels(ctx, 1); err != nil || len(r.Data) != 1 || *r.Data[0].AvailableUnits != 6 {
		t.Fatal(r, err)
	}
	if r, err := c.ListOrders(ctx, 1); err != nil || len(r.Data) != 1 || *r.Data[0].Items[0].Quantity != 2 {
		t.Fatal(r, err)
	}
	if r, err := c.ListPromotions(ctx, 1); err != nil || len(r.Data) != 1 || !r.Data[0].InEffect {
		t.Fatal(r, err)
	}
	event := Event{ID: "batch:1", Type: "stock.checked", Data: map[string]int{"count": 12}}
	for _, want := range []string{"received", "duplicate"} {
		if r, err := c.SubmitEvent(ctx, event); err != nil || r.Status != want {
			t.Fatal(r, err)
		}
	}
	if n != len(paths) {
		t.Fatal(n)
	}
}

func TestValidation(t *testing.T) {
	c := New("mock-token")
	c.http.Transport = transport(func(*http.Request) (*http.Response, error) {
		t.Fatal("invalid request left SDK")
		return nil, nil
	})
	ctx := context.Background()
	for _, p := range []int{0, 100001} {
		if _, err := c.ListSales(ctx, p); err == nil {
			t.Fatal(p)
		}
	}
	for _, event := range []Event{
		{ID: "", Type: "test", Data: []int{}}, {ID: "1", Type: "space here", Data: []int{}},
		{ID: "1", Type: "test", Data: nil}, {ID: "1", Type: "test", Data: 42},
		{ID: "1", Type: "test", Data: []string{strings.Repeat("x", 16384)}},
	} {
		if _, err := c.SubmitEvent(ctx, event); err == nil {
			t.Fatal("invalid event accepted")
		}
	}
	for _, k := range []string{"", "bad\r\nkey"} {
		c.key = k
		if _, err := c.ListProducts(ctx, 1); err == nil {
			t.Fatal("invalid key accepted")
		}
	}
}

func TestErrorsAndRedirects(t *testing.T) {
	c := NewWithTimeout("mock-token", 500*time.Millisecond)
	if c.http.Timeout != 500*time.Millisecond {
		t.Fatal(c.http.Timeout)
	}
	for _, code := range []int{307, 401, 429, 503, 200} {
		calls := 0
		c.http.Transport = transport(func(*http.Request) (*http.Response, error) {
			calls++
			if calls > 1 {
				t.Fatal("unexpected redirect or retry")
			}
			r := mock(code, `<html>error</html>`)
			r.Header.Set("Retry-After", "60")
			r.Header.Set("Location", "https://example.invalid/other")
			return r, nil
		})
		_, err := c.ListProducts(context.Background(), 1)
		if err == nil || strings.Contains(err.Error(), "mock-token") {
			t.Fatal(err)
		}
		var e *APIError
		if code != 200 && (!errors.As(err, &e) || e.StatusCode != code || e.RetryAfter != "60") {
			t.Fatal(err)
		}
	}
}

func TestFiltersAndRecords(t *testing.T) {
	ctx := context.Background()
	c := New("mock-token")
	var expectedPath, responseBody string
	c.http.Transport = transport(func(req *http.Request) (*http.Response, error) {
		if req.Method != "GET" || req.URL.RequestURI() != expectedPath ||
			req.Header.Get("Authorization") != "Bearer mock-token" {
			t.Fatalf("Unexpected request to %s", req.URL.Path)
		}
		return mock(200, responseBody), nil
	})
	const pageBody = `{"page":2,"more":false,"data":[]}`
	expectedPath, responseBody = "/v1/products?page=2&classification_id=7&min_price_pence=0&q=caf%C3%A9%20%2B%26%3D%2F%25%3F%23%2C%20caf%C3%A9%20%2B%26%3D%2F%25%3F%23%2C%20caf%C3%A9%20%2B%26%3D%2F%25%3F%23&sku=COFFEE-FW", pageBody
	if page, err := c.ListProductsFiltered(ctx, 2, Filters{"classification_id": "7", "min_price_pence": "0", "q": "café +&=/%?#, café +&=/%?#, café +&=/%?#", "sku": "COFFEE-FW"}); err != nil || page.Page != 2 {
		t.Fatal(err)
	}
	expectedPath, responseBody = "/v1/products/42", `{"data":{"id":42,"name":"Flat White","sku":"COFFEE-FW","revision":2,"classification":"Hot Drinks","price_pence":245,"vat_basis_points":2000,"description":"Espresso with steamed milk","classification_id":7,"channels":["pos","menu"],"selling_options":[{"code":"each","type":"each","units":1,"label":"Each","price_pence":245}],"modifiers":[{"id":"oat","name":"Oat milk","kind":"Substitution","charge_pence":30,"allergens":["gluten"],"choice":{"name":"Milk","min":0,"max":1}}],"photo_ids":[2],"contains_codes":["milk"],"may_contain_codes":null,"extra_nested":[{"visible":false}]},"version":3}`
	if row, err := c.GetProduct(ctx, 42); err != nil || row.Data.ID != 42 || *row.Data.Modifiers[0].Choice.Max != 1 || *row.Data.SellingOptions[0].Code != "each" || row.Data.MayContainCodes != nil || *row.Version != 3 || !strings.Contains(string(row.RawData), "extra_nested") {
		t.Fatal(err)
	}

	expectedPath, responseBody = "/v1/sales?page=2&order_id=45", pageBody
	if page, err := c.ListSalesFiltered(ctx, 2, Filters{"order_id": "45"}); err != nil || page.Page != 2 {
		t.Fatal(err)
	}
	expectedPath, responseBody = "/v1/sales/88", `{"data":{"id":88,"reference":"TR-0810-00010001","sold_at":"2026-10-08 11:23:05","sku":"COFFEE-FW","name":"Flat White","quantity":2,"gross_pence":490,"net_pence":408,"order_id":45}}`
	if row, err := c.GetSale(ctx, 88); err != nil || row.Data.ID != 88 || *row.Data.OrderID != 45 {
		t.Fatal(err)
	}

	expectedPath, responseBody = "/v1/transactions?page=2&method=cash", pageBody
	if page, err := c.ListTransactionsFiltered(ctx, 2, Filters{"method": "cash"}); err != nil || page.Page != 2 {
		t.Fatal(err)
	}
	expectedPath, responseBody = "/v1/transactions/37", `{"data":{"id":37,"reference":"TR-0810-00010001","total_pence":490,"created_at":"2026-10-08 11:23:05","method":"cash","tip_pence":0,"state":"paid","amount_pence":490}}`
	if row, err := c.GetTransaction(ctx, 37); err != nil || row.Data.ID != 37 || *row.Data.AmountPence != 490 {
		t.Fatal(err)
	}

	expectedPath, responseBody = "/v1/recipes?page=2&ingredient_id=7", pageBody
	if page, err := c.ListRecipesFiltered(ctx, 2, Filters{"ingredient_id": "7"}); err != nil || page.Page != 2 {
		t.Fatal(err)
	}
	expectedPath, responseBody = "/v1/recipes/4", `{"data":{"id":4,"name":"Flat White","revision":2,"updated_at":"2026-10-08 07:12:00","ingredients":[{"recipe_id":4,"name":"Coffee","quantity":"18.000","unit":"g","ingredient_id":7},{"recipe_id":4,"name":"Milk","quantity":"125.000","unit":"ml"}]}}`
	if row, err := c.GetRecipe(ctx, 4); err != nil || row.Data.ID != 4 || *row.Data.Ingredients[0].IngredientID != 7 {
		t.Fatal(err)
	}

	expectedPath, responseBody = "/v1/customers?page=2&q=Example%20Company", pageBody
	if page, err := c.ListCustomersFiltered(ctx, 2, Filters{"q": "Example Company"}); err != nil || page.Page != 2 {
		t.Fatal(err)
	}
	expectedPath, responseBody = "/v1/customers/32", `{"data":{"id":32,"name":"Example Customer","email":"customer@example.com","phone":"+44 1632 960123","updated_at":"2026-10-08 10:21:00","created_at":"2025-01-01 00:00:00"}}`
	if row, err := c.GetCustomer(ctx, 32); err != nil || row.Data.ID != 32 || *row.Data.CreatedAt != "2025-01-01 00:00:00" {
		t.Fatal(err)
	}

	expectedPath, responseBody = "/v1/stock?page=2&out_of_stock=false", pageBody
	if page, err := c.ListStockLevelsFiltered(ctx, 2, Filters{"out_of_stock": "false"}); err != nil || page.Page != 2 {
		t.Fatal(err)
	}
	expectedPath, responseBody = "/v1/stock/24", `{"data":{"product_id":24,"sku":"COFFEE-FW","name":"Flat White","tracked":true,"available_units":6,"minimum_units":1,"out_of_stock":false,"low_stock":false,"low_stock_threshold":0},"version":7}`
	if row, err := c.GetStockLevel(ctx, 24); err != nil || row.Data.ProductID != 24 || *row.Version != 7 || *row.Data.LowStock {
		t.Fatal(err)
	}

	expectedPath, responseBody = "/v1/orders?page=2&state=ready", pageBody
	if page, err := c.ListOrdersFiltered(ctx, 2, Filters{"state": "ready"}); err != nil || page.Page != 2 {
		t.Fatal(err)
	}
	expectedPath, responseBody = "/v1/orders/88", `{"data":{"id":88,"reference":"TR-0810-00010001","source":"pos","state":"ready","customer_id":32,"total_pence":490,"created_at":"2026-10-08 11:23:05","updated_at":"2026-10-08 11:25:00","items":[{"product_id":24,"name":"Flat White","quantity":2,"line_pence":490}],"item_count":2}}`
	if row, err := c.GetOrder(ctx, 88); err != nil || row.Data.ID != 88 || *row.Data.Items[0].LinePence != 490 {
		t.Fatal(err)
	}

	expectedPath, responseBody = "/v1/promotions?page=2&in_effect=true", pageBody
	if page, err := c.ListPromotionsFiltered(ctx, 2, Filters{"in_effect": "true"}); err != nil || page.Page != 2 {
		t.Fatal(err)
	}
	expectedPath, responseBody = "/v1/promotions/18", `{"data":{"id":18,"name":"Autumn Coffee","kind":"percent","value":1250,"minimum":1,"product_id":24,"classification_id":null,"selling_option":null,"starts_on":"2026-10-01","ends_on":"2026-10-31","active":true,"in_effect":true,"updated_at":"2026-10-01 08:00:00","show_on_menu":true}}`
	if row, err := c.GetPromotion(ctx, 18); err != nil || row.Data.ID != 18 || !*row.Data.ShowOnMenu {
		t.Fatal(err)
	}

	expectedPath, responseBody = "/v1/products/42", `{"data":[]}`
	if _, err := c.GetProduct(ctx, 42); err == nil {
		t.Fatal("Accepted invalid record")
	}
	c.http.Transport = transport(func(*http.Request) (*http.Response, error) { return mock(404, "{}"), nil })
	var apiErr *APIError
	if _, err := c.GetProduct(ctx, 42); !errors.As(err, &apiErr) || apiErr.StatusCode != 404 {
		t.Fatal(err)
	}
}

func TestInvalidIDsAndFilters(t *testing.T) {
	ctx := context.Background()
	c := New("mock-token")
	c.http.Transport = transport(func(*http.Request) (*http.Response, error) { t.Fatal("Unexpected network request"); return nil, nil })
	if _, err := c.GetProduct(ctx, 0); err == nil {
		t.Fatal("Accepted zero ID")
	}
	if _, err := c.GetStockLevel(ctx, -1); err == nil {
		t.Fatal("Accepted negative ID")
	}
	for _, key := range []string{"", "page", "page[]", "page%00", "q&page"} {
		if _, err := c.ListProductsFiltered(ctx, 1, Filters{key: "2"}); err == nil {
			t.Fatal("Accepted invalid filter")
		}
	}
	c.http.Transport = transport(func(*http.Request) (*http.Response, error) { return nil, context.DeadlineExceeded })
	if _, err := c.ListCustomersFiltered(ctx, 1, Filters{"q": "PrivateName"}); !errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), "PrivateName") {
		t.Fatal("Customer query leaked or timeout lost")
	}
}

func TestCallApi(t *testing.T) {
	ctx := context.Background()
	client := New("fake-key")
	count := 0
	client.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		count++
		if r.Method == "GET" {
			if r.URL.RequestURI() != "/v1/categories?fields=id%2Cname&page=2" {
				t.Fatal("wrong query")
			}
			return mock(200, "{\"total\":0}"), nil
		}
		if r.Header.Get("Idempotency-Key") != "customer-041" || r.Header.Get("Content-Type") != "application/json" {
			t.Fatal("wrong headers")
		}
		if !((r.Method == "POST" && r.URL.Path == "/v1/sandbox/customers") || (r.Method == "PATCH" && r.URL.Path == "/v1/sandbox/customers/4")) {
			t.Fatal("wrong path or verb")
		}
		return mock(201, "{\"data\":{\"id\":4}}"), nil
	})
	if raw, err := client.CallApi(ctx, "GET", "categories", Filters{"page": "2", "fields": "id,name"}, nil, ""); err != nil || string(raw) != "{\"total\":0}" {
		t.Fatal("unexpected metadata", err)
	}
	body := map[string]string{"name": "Alice"}
	for verb, path := range map[string]string{"POST": "sandbox/customers", "PATCH": "sandbox/customers/4"} {
		if _, err := client.CallApi(ctx, verb, path, nil, body, "customer-041"); err != nil {
			t.Fatal(err)
		}
	}
	for _, bad := range []string{"../products", "https://example.com", "stock?x=1"} {
		if _, err := client.CallApi(ctx, "GET", bad, nil, nil, ""); err == nil {
			t.Fatal("invalid path accepted")
		}
	}
	for _, key := range []string{"", "wrong\nheader: bad"} {
		if _, err := client.CallApi(ctx, "PATCH", "customers/2", nil, body, key); err == nil {
			t.Fatal("invalid key accepted")
		}
	}
	if count != 3 {
		t.Fatal("unexpected requests")
	}
}
