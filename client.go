package seatsaero

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultBaseURL = "https://seats.aero"
	authHeader     = "Partner-Authorization"
)

type Config struct {
	APIKey     string
	BaseURL    string
	HTTPClient *http.Client
}

type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

func NewClient(cfg Config) *Client {
	base := strings.TrimRight(cfg.BaseURL, "/")
	if base == "" {
		base = defaultBaseURL
	}
	hc := cfg.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	return &Client{apiKey: cfg.APIKey, baseURL: base, httpClient: hc}
}

func (c *Client) GetRoutes(ctx context.Context, params RoutesParams) (*RoutesResponse, error) {
	if params.Source == "" {
		return nil, errors.New("source is required")
	}
	q := url.Values{}
	q.Set("source", params.Source)

	b, err := c.doRaw(ctx, http.MethodGet, "/partnerapi/routes", q)
	if err != nil {
		return nil, err
	}

	var wrapped RoutesResponse
	if err := json.Unmarshal(b, &wrapped); err == nil && wrapped.Data != nil {
		return &wrapped, nil
	}

	var flat []Route
	if err := json.Unmarshal(b, &flat); err != nil {
		return nil, err
	}
	return &RoutesResponse{Data: flat}, nil
}

func (c *Client) CachedSearch(ctx context.Context, params CachedSearchParams) (*CachedSearchResponse, error) {
	if params.OriginAirport == "" || params.DestinationAirport == "" {
		return nil, errors.New("origin_airport and destination_airport are required")
	}
	q := params.ToQuery()

	var out CachedSearchResponse
	if err := c.doJSON(ctx, http.MethodGet, "/partnerapi/search", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) BulkAvailability(ctx context.Context, params BulkAvailabilityParams) (*BulkAvailabilityResponse, error) {
	if params.Source == "" {
		return nil, errors.New("source is required")
	}
	q := params.ToQuery()

	var out BulkAvailabilityResponse
	if err := c.doJSON(ctx, http.MethodGet, "/partnerapi/availability", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) doJSON(ctx context.Context, method, path string, query url.Values, out any) error {
	b, err := c.doRaw(ctx, method, path, query)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}

func (c *Client) doRaw(ctx context.Context, method, path string, query url.Values) ([]byte, error) {
	if c.apiKey == "" {
		return nil, errors.New("missing API key")
	}
	u := c.baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, method, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("accept", "application/json")
	req.Header.Set(authHeader, c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	b, err := io.ReadAll(io.LimitReader(resp.Body, 10*1024*1024))
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("seats.aero API %d: %s", resp.StatusCode, string(b))
	}
	return b, nil
}
