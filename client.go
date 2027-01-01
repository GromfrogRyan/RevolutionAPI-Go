// Package revolution provides a synchronous client for RevolutionAPI v1.
package revolution

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const origin = "https://api.revolutionpos.co.uk"

var eventName = regexp.MustCompile(`^[A-Za-z0-9_.:-]{1,80}$`)

// Client is safe for concurrent calls.
type Client struct {
	key  string
	http *http.Client
}

// New creates a client with a ten-second timeout. An empty key allows only GetStatus.
func New(key string) *Client {
	return NewWithTimeout(key, 10*time.Second)
}

// NewWithTimeout sets the per-request timeout. Non-positive values use ten seconds.
func NewWithTimeout(key string, timeout time.Duration) *Client {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	return &Client{key: key, http: &http.Client{
		Timeout:       timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// APIError represents an HTTP error without including the request or response body.
type APIError struct {
	StatusCode int
	RetryAfter string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("RevolutionAPI returned HTTP %d", e.StatusCode)
}

func (c *Client) request(ctx context.Context, path string, body []byte, result any) error {
	method := http.MethodGet
	if body != nil {
		method = http.MethodPost
	}
	return c.send(ctx, method, path, body, "", result)
}

func (c *Client) send(ctx context.Context, method, path string, body []byte, idempotencyKey string, result any) error {
	req, err := http.NewRequestWithContext(ctx, method, origin+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	if path != "/v1/status" {
		if c.key == "" {
			return errors.New("RevolutionAPI requires a shop key")
		}
		for _, ch := range c.key {
			if ch < 33 || ch > 126 {
				return errors.New("invalid shop key")
			}
		}
		req.Header.Set("Authorization", "Bearer "+c.key)
	}
	if idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", idempotencyKey)
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// A query can contain customer details. Keep it out of transport errors.
		var transportError *url.Error
		if errors.As(err, &transportError) {
			return fmt.Errorf("RevolutionAPI request failed: %w", transportError.Err)
		}
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &APIError{StatusCode: resp.StatusCode, RetryAfter: resp.Header.Get("Retry-After")}
	}
	const limit = 16 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return err
	}
	if len(data) > limit {
		return errors.New("RevolutionAPI response exceeds 16 MiB")
	}
	data = bytes.TrimSpace(data)
	if len(data) == 0 || data[0] != '{' || json.Unmarshal(data, result) != nil {
		return errors.New("invalid RevolutionAPI JSON response")
	}
	return nil
}

var apiPath = regexp.MustCompile("^(sandbox/)?[a-z][a-z0-9-]*(/[1-9][0-9]{0,18})?$")
var apiIdempotency = regexp.MustCompile("^[A-Za-z0-9_.:-]{8,100}$")

// CallApi returns the entire v1 JSON response, including metadata. Use a path relative
// to v1. For GET pass nil as body and an empty idempotency key.
func (c *Client) CallApi(ctx context.Context, method, resource string, query Filters, body any, idempotencyKey string) (json.RawMessage, error) {
	if !apiPath.MatchString(resource) || (resource == "status" && (method != http.MethodGet || len(query) > 0)) {
		return nil, errors.New("invalid relative resource")
	}
	path := "/v1/" + resource
	if len(query) > 0 {
		params := url.Values{}
		for name, value := range query {
			if !filterName.MatchString(name) {
				return nil, errors.New("invalid query parameter")
			}
			params.Set(name, value)
		}
		path += "?" + strings.ReplaceAll(params.Encode(), "+", "%20")
	}
	var payload []byte
	switch method {
	case http.MethodGet:
		if body != nil || idempotencyKey != "" {
			return nil, errors.New("GET takes query parameters only")
		}
	case http.MethodPost, http.MethodPatch:
		if len(query) > 0 {
			return nil, errors.New("only GET accepts query parameters")
		}
		target := strings.TrimPrefix(resource, "sandbox/")
		if (target != "quote" || idempotencyKey != "") && !apiIdempotency.MatchString(idempotencyKey) {
			return nil, errors.New("supply an idempotency key for writes")
		}
		var err error
		payload, err = json.Marshal(body)
		if err != nil || len(payload) == 0 || payload[0] != '{' {
			return nil, errors.New("expected a JSON object")
		}
		limit := 128 << 10
		if target == "images" {
			limit = 3 << 20
		}
		if len(payload) > limit {
			return nil, errors.New("request exceeds the body limit")
		}
	default:
		return nil, errors.New("unsupported HTTP method")
	}
	var result json.RawMessage
	err := c.send(ctx, method, path, payload, idempotencyKey, &result)
	return result, err
}

// GetStatus checks the public API without sending any credentials.
func (c *Client) GetStatus(ctx context.Context) (Status, error) {
	var status Status
	err := c.request(ctx, "/v1/status", nil, &status)
	if err == nil && (status.Service != "RevolutionAPI" || status.Version != 1) {
		err = errors.New("unexpected RevolutionAPI service or version")
	}
	return status, err
}

// Filters maps parameter names to unencoded values. Pass the page separately.
type Filters map[string]string

var filterName = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

type envelope struct {
	Data    json.RawMessage `json:"data"`
	Page    int             `json:"page"`
	More    *bool           `json:"more"`
	Version *int64          `json:"version"`
}

func list[T any](ctx context.Context, c *Client, resource string, page int, filters Filters) (Page[T], error) {
	var result Page[T]
	if page < 1 || page > 100000 {
		return result, errors.New("page must be between 1 and 100000")
	}
	path := resource + "?page=" + strconv.Itoa(page)
	if len(filters) > 0 {
		query := url.Values{}
		for name, value := range filters {
			if !filterName.MatchString(name) || name == "page" {
				return result, errors.New("invalid or reserved filter name")
			}
			query.Set(name, value)
		}
		path += "&" + strings.ReplaceAll(query.Encode(), "+", "%20")
	}
	var raw envelope
	if err := c.request(ctx, path, nil, &raw); err != nil {
		return result, err
	}
	if raw.Page != page || raw.More == nil || json.Unmarshal(raw.Data, &result.Data) != nil || result.Data == nil {
		return Page[T]{}, errors.New("invalid RevolutionAPI page")
	}
	result.Page = raw.Page
	result.More = *raw.More
	result.Version = raw.Version
	result.RawData = raw.Data
	return result, nil
}

func record[T any](ctx context.Context, c *Client, resource string, id int64) (Record[T], error) {
	var result Record[T]
	if id < 1 {
		return result, errors.New("record ID must be positive")
	}
	var raw envelope
	if err := c.request(ctx, resource+"/"+strconv.FormatInt(id, 10), nil, &raw); err != nil {
		return result, err
	}
	if len(raw.Data) == 0 || raw.Data[0] != '{' || json.Unmarshal(raw.Data, &result.Data) != nil {
		return Record[T]{}, errors.New("invalid RevolutionAPI record")
	}
	result.Version = raw.Version
	result.RawData = raw.Data
	return result, nil
}

func (c *Client) ListProducts(ctx context.Context, page int) (Page[Product], error) {
	return c.ListProductsFiltered(ctx, page, nil)
}

func (c *Client) ListProductsFiltered(ctx context.Context, page int, filters Filters) (Page[Product], error) {
	return list[Product](ctx, c, "/v1/products", page, filters)
}

func (c *Client) GetProduct(ctx context.Context, id int64) (Record[Product], error) {
	return record[Product](ctx, c, "/v1/products", id)
}

func (c *Client) ListSales(ctx context.Context, page int) (Page[SaleLine], error) {
	return c.ListSalesFiltered(ctx, page, nil)
}

func (c *Client) ListSalesFiltered(ctx context.Context, page int, filters Filters) (Page[SaleLine], error) {
	return list[SaleLine](ctx, c, "/v1/sales", page, filters)
}

func (c *Client) GetSale(ctx context.Context, id int64) (Record[SaleLine], error) {
	return record[SaleLine](ctx, c, "/v1/sales", id)
}

func (c *Client) ListTransactions(ctx context.Context, page int) (Page[Transaction], error) {
	return c.ListTransactionsFiltered(ctx, page, nil)
}

func (c *Client) ListTransactionsFiltered(ctx context.Context, page int, filters Filters) (Page[Transaction], error) {
	return list[Transaction](ctx, c, "/v1/transactions", page, filters)
}

func (c *Client) GetTransaction(ctx context.Context, id int64) (Record[Transaction], error) {
	return record[Transaction](ctx, c, "/v1/transactions", id)
}

func (c *Client) ListRecipes(ctx context.Context, page int) (Page[Recipe], error) {
	return c.ListRecipesFiltered(ctx, page, nil)
}

func (c *Client) ListRecipesFiltered(ctx context.Context, page int, filters Filters) (Page[Recipe], error) {
	return list[Recipe](ctx, c, "/v1/recipes", page, filters)
}

func (c *Client) GetRecipe(ctx context.Context, id int64) (Record[Recipe], error) {
	return record[Recipe](ctx, c, "/v1/recipes", id)
}

func (c *Client) ListCustomers(ctx context.Context, page int) (Page[Customer], error) {
	return c.ListCustomersFiltered(ctx, page, nil)
}

func (c *Client) ListCustomersFiltered(ctx context.Context, page int, filters Filters) (Page[Customer], error) {
	return list[Customer](ctx, c, "/v1/customers", page, filters)
}

func (c *Client) GetCustomer(ctx context.Context, id int64) (Record[Customer], error) {
	return record[Customer](ctx, c, "/v1/customers", id)
}

func (c *Client) ListStockLevels(ctx context.Context, page int) (Page[StockLevel], error) {
	return c.ListStockLevelsFiltered(ctx, page, nil)
}

func (c *Client) ListStockLevelsFiltered(ctx context.Context, page int, filters Filters) (Page[StockLevel], error) {
	return list[StockLevel](ctx, c, "/v1/stock", page, filters)
}

func (c *Client) GetStockLevel(ctx context.Context, productID int64) (Record[StockLevel], error) {
	return record[StockLevel](ctx, c, "/v1/stock", productID)
}

func (c *Client) ListOrders(ctx context.Context, page int) (Page[Order], error) {
	return c.ListOrdersFiltered(ctx, page, nil)
}

func (c *Client) ListOrdersFiltered(ctx context.Context, page int, filters Filters) (Page[Order], error) {
	return list[Order](ctx, c, "/v1/orders", page, filters)
}

func (c *Client) GetOrder(ctx context.Context, id int64) (Record[Order], error) {
	return record[Order](ctx, c, "/v1/orders", id)
}

func (c *Client) ListPromotions(ctx context.Context, page int) (Page[Promotion], error) {
	return c.ListPromotionsFiltered(ctx, page, nil)
}

func (c *Client) ListPromotionsFiltered(ctx context.Context, page int, filters Filters) (Page[Promotion], error) {
	return list[Promotion](ctx, c, "/v1/promotions", page, filters)
}

func (c *Client) GetPromotion(ctx context.Context, id int64) (Record[Promotion], error) {
	return record[Promotion](ctx, c, "/v1/promotions", id)
}

// SubmitEvent sends a single event to the shop inbox. Matching workflows may run.
func (c *Client) SubmitEvent(ctx context.Context, event Event) (Receipt, error) {
	var receipt Receipt
	if !eventName.MatchString(event.ID) || !eventName.MatchString(event.Type) {
		return receipt, errors.New("event ID and type must match [A-Za-z0-9_.:-]{1,80}")
	}
	data, err := json.Marshal(event.Data)
	if err != nil || (data[0] != '{' && data[0] != '[') {
		return receipt, errors.New("event data must encode a JSON object or array")
	}
	event.Data = json.RawMessage(data)
	body, err := json.Marshal(event)
	if err != nil {
		return receipt, err
	}
	if len(body) > 16384 {
		return receipt, errors.New("event exceeds 16 KiB")
	}
	err = c.request(ctx, "/v1/webhooks", body, &receipt)
	if err == nil && receipt.Status != "received" && receipt.Status != "duplicate" {
		err = errors.New("invalid RevolutionAPI event receipt")
	}
	return receipt, err
}
