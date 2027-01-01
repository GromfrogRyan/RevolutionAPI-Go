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
