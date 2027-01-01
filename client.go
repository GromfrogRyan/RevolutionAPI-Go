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
	"regexp"
	"strconv"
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
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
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

// GetStatus checks the public API without sending any credentials.
func (c *Client) GetStatus(ctx context.Context) (Status, error) {
	var status Status
	err := c.request(ctx, "/v1/status", nil, &status)
	if err == nil && (status.Service != "RevolutionAPI" || status.Version != 1) {
		err = errors.New("unexpected RevolutionAPI service or version")
	}
	return status, err
}

func list[T any](ctx context.Context, c *Client, resource string, page int) (Page[T], error) {
	var result Page[T]
	if page < 1 || page > 100000 {
		return result, errors.New("page must be between 1 and 100000")
	}
	err := c.request(ctx, resource+"?page="+strconv.Itoa(page), nil, &result)
	if err == nil && (result.Page != page || result.Data == nil) {
		err = errors.New("invalid RevolutionAPI page")
	}
	return result, err
}

func (c *Client) ListProducts(ctx context.Context, page int) (Page[Product], error) {
	return list[Product](ctx, c, "/v1/products", page)
}

func (c *Client) ListSales(ctx context.Context, page int) (Page[SaleLine], error) {
	return list[SaleLine](ctx, c, "/v1/sales", page)
}

func (c *Client) ListTransactions(ctx context.Context, page int) (Page[Transaction], error) {
	return list[Transaction](ctx, c, "/v1/transactions", page)
}

func (c *Client) ListRecipes(ctx context.Context, page int) (Page[Recipe], error) {
	return list[Recipe](ctx, c, "/v1/recipes", page)
}

func (c *Client) ListCustomers(ctx context.Context, page int) (Page[Customer], error) {
	return list[Customer](ctx, c, "/v1/customers", page)
}

func (c *Client) ListStockLevels(ctx context.Context, page int) (Page[StockLevel], error) {
	return list[StockLevel](ctx, c, "/v1/stock", page)
}

func (c *Client) ListOrders(ctx context.Context, page int) (Page[Order], error) {
	return list[Order](ctx, c, "/v1/orders", page)
}

func (c *Client) ListPromotions(ctx context.Context, page int) (Page[Promotion], error) {
	return list[Promotion](ctx, c, "/v1/promotions", page)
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
