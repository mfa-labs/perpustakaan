package domain

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// CloudflareClient talks to the Cloudflare v4 API.
type CloudflareClient struct {
	baseURL string
	token   string
	http    *http.Client
}

// NewCloudflareClient builds a Cloudflare API client.
func NewCloudflareClient(baseURL, token string) *CloudflareClient {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = "https://api.cloudflare.com/client/v4"
	}
	return &CloudflareClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		http:    &http.Client{Timeout: 20 * time.Second},
	}
}

// Zone is a Cloudflare zone.
type Zone struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// CFRecord is a Cloudflare DNS record.
type CFRecord struct {
	ID      string `json:"id,omitempty"`
	Type    string `json:"type"`
	Name    string `json:"name"`
	Content string `json:"content"`
	Proxied bool   `json:"proxied"`
	TTL     int    `json:"ttl"`
}

type cfEnvelope struct {
	Success bool            `json:"success"`
	Errors  []cfError       `json:"errors"`
	Result  json.RawMessage `json:"result"`
}

type cfError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (c *CloudflareClient) do(ctx context.Context, method, path string, query url.Values, body any, out any) error {
	endpoint := c.baseURL + path
	if len(query) > 0 {
		endpoint += "?" + query.Encode()
	}
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}

	var env cfEnvelope
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &env)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		message := strings.TrimSpace(string(raw))
		if len(env.Errors) > 0 {
			parts := make([]string, 0, len(env.Errors))
			for _, e := range env.Errors {
				if e.Message != "" {
					parts = append(parts, e.Message)
				}
			}
			if len(parts) > 0 {
				message = strings.Join(parts, "; ")
			}
		}
		if len(message) > 300 {
			message = message[:300]
		}
		return &HTTPError{Status: resp.StatusCode, Message: message}
	}
	if !env.Success && len(env.Errors) > 0 {
		parts := make([]string, 0, len(env.Errors))
		for _, e := range env.Errors {
			if e.Message != "" {
				parts = append(parts, e.Message)
			}
		}
		return fmt.Errorf("Cloudflare: %s", strings.Join(parts, "; "))
	}
	if out != nil && len(env.Result) > 0 {
		if err := json.Unmarshal(env.Result, out); err != nil {
			return fmt.Errorf("decode Cloudflare result: %w", err)
		}
	}
	return nil
}

// ListZones finds zones accessible by the token matching name.
func (c *CloudflareClient) ListZones(ctx context.Context, name string) ([]Zone, error) {
	query := url.Values{}
	if name != "" {
		query.Set("name", name)
	}
	var zones []Zone
	if err := c.do(ctx, http.MethodGet, "/zones", query, nil, &zones); err != nil {
		return nil, err
	}
	return zones, nil
}

// ListRecords lists DNS records in a zone matching an optional type and name.
func (c *CloudflareClient) ListRecords(ctx context.Context, zoneID, recordType, name string) ([]CFRecord, error) {
	query := url.Values{}
	if recordType != "" {
		query.Set("type", recordType)
	}
	if name != "" {
		query.Set("name", name)
	}
	query.Set("per_page", "100")
	var records []CFRecord
	path := "/zones/" + url.PathEscape(zoneID) + "/dns_records"
	if err := c.do(ctx, http.MethodGet, path, query, nil, &records); err != nil {
		return nil, err
	}
	return records, nil
}

// CreateRecord creates a DNS record.
func (c *CloudflareClient) CreateRecord(ctx context.Context, zoneID string, rec CFRecord) (CFRecord, error) {
	if rec.TTL == 0 {
		rec.TTL = 1
	}
	var created CFRecord
	path := "/zones/" + url.PathEscape(zoneID) + "/dns_records"
	if err := c.do(ctx, http.MethodPost, path, nil, rec, &created); err != nil {
		return CFRecord{}, err
	}
	return created, nil
}

// UpdateRecord replaces a DNS record.
func (c *CloudflareClient) UpdateRecord(ctx context.Context, zoneID, recordID string, rec CFRecord) (CFRecord, error) {
	if rec.TTL == 0 {
		rec.TTL = 1
	}
	var updated CFRecord
	path := "/zones/" + url.PathEscape(zoneID) + "/dns_records/" + url.PathEscape(recordID)
	if err := c.do(ctx, http.MethodPut, path, nil, rec, &updated); err != nil {
		return CFRecord{}, err
	}
	return updated, nil
}

// DeleteRecord removes a DNS record, treating a missing record as success.
func (c *CloudflareClient) DeleteRecord(ctx context.Context, zoneID, recordID string) error {
	path := "/zones/" + url.PathEscape(zoneID) + "/dns_records/" + url.PathEscape(recordID)
	err := c.do(ctx, http.MethodDelete, path, nil, nil, nil)
	if err != nil && isHTTPNotFound(err) {
		return nil
	}
	return err
}

// EnsureRecord idempotently makes the DNS record match rec and returns the
// stored record.
func (c *CloudflareClient) EnsureRecord(ctx context.Context, zoneID string, rec CFRecord) (CFRecord, error) {
	if rec.TTL == 0 {
		rec.TTL = 1
	}
	existing, err := c.ListRecords(ctx, zoneID, rec.Type, rec.Name)
	if err != nil {
		return CFRecord{}, err
	}
	for _, current := range existing {
		if strings.EqualFold(current.Type, rec.Type) &&
			strings.EqualFold(current.Name, rec.Name) &&
			current.Content == rec.Content {
			if current.Proxied != rec.Proxied {
				return c.UpdateRecord(ctx, zoneID, current.ID, rec)
			}
			return current, nil
		}
	}
	if len(existing) > 0 {
		return c.UpdateRecord(ctx, zoneID, existing[0].ID, rec)
	}
	return c.CreateRecord(ctx, zoneID, rec)
}
