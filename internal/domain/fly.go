package domain

import (
	"bytes"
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

// FlyClient talks to the Fly Machines API certificates resource.
type FlyClient struct {
	baseURL string
	token   string
	app     string
	http    *http.Client
}

// NewFlyClient builds a Fly Machines API client.
func NewFlyClient(baseURL, token, app string) *FlyClient {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = "https://api.machines.dev"
	}
	return &FlyClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		app:     app,
		http:    &http.Client{Timeout: 20 * time.Second},
	}
}

// CertValidation reports which Fly domain validations currently pass.
type CertValidation struct {
	DNSConfigured          bool `json:"dns_configured"`
	ALPNConfigured         bool `json:"alpn_configured"`
	HTTPConfigured         bool `json:"http_configured"`
	OwnershipTXTConfigured bool `json:"ownership_txt_configured"`
}

// CertDNSRequirements describes the DNS records Fly needs for a hostname.
type CertDNSRequirements struct {
	A             []string `json:"a"`
	AAAA          []string `json:"aaaa"`
	CNAME         string   `json:"cname"`
	ACMEChallenge struct {
		Name   string `json:"name"`
		Target string `json:"target"`
	} `json:"acme_challenge"`
	Ownership struct {
		Name     string `json:"name"`
		AppValue string `json:"app_value"`
		OrgValue string `json:"org_value"`
	} `json:"ownership"`
}

// CertInfo is the Fly certificate status for one hostname.
type CertInfo struct {
	Hostname         string              `json:"hostname"`
	Status           string              `json:"status"`
	Configured       bool                `json:"configured"`
	ACMERequested    bool                `json:"acme_requested"`
	Validation       CertValidation      `json:"validation"`
	ValidationErrors []string            `json:"validation_errors"`
	DNSRequirements  CertDNSRequirements `json:"dns_requirements"`
}

func escapeFlyHost(host string) string {
	escaped := url.PathEscape(host)
	return strings.ReplaceAll(escaped, "*", "%2A")
}

func (f *FlyClient) certPath(host string) string {
	return "/v1/apps/" + url.PathEscape(f.app) + "/certificates/" + escapeFlyHost(host)
}

func (f *FlyClient) do(ctx context.Context, method, path string, body any, out any) error {
	endpoint := f.baseURL + path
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
	req.Header.Set("Authorization", "Bearer "+f.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := f.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode == http.StatusNotFound {
		return ErrCertNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		message := strings.TrimSpace(string(raw))
		var parsed struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(raw, &parsed) == nil && parsed.Error != "" {
			message = parsed.Error
		}
		if len(message) > 300 {
			message = message[:300]
		}
		return &HTTPError{Status: resp.StatusCode, Message: message}
	}
	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return fmt.Errorf("decode Fly result: %w", err)
		}
	}
	return nil
}

// EnsureCertificate requests an ACME certificate for host, returning the
// existing certificate when it already exists.
func (f *FlyClient) EnsureCertificate(ctx context.Context, host string) (*CertInfo, error) {
	var info CertInfo
	path := "/v1/apps/" + url.PathEscape(f.app) + "/certificates/acme"
	err := f.do(ctx, http.MethodPost, path, map[string]string{"hostname": host}, &info)
	if err == nil {
		return &info, nil
	}
	var he *HTTPError
	if errors.As(err, &he) &&
		(he.Status == http.StatusConflict || he.Status == http.StatusUnprocessableEntity || he.Status == http.StatusBadRequest) {
		if existing, getErr := f.GetCertificate(ctx, host); getErr == nil {
			return existing, nil
		}
	}
	return nil, err
}

// GetCertificate reads the certificate status for host.
func (f *FlyClient) GetCertificate(ctx context.Context, host string) (*CertInfo, error) {
	var info CertInfo
	if err := f.do(ctx, http.MethodGet, f.certPath(host), nil, &info); err != nil {
		return nil, err
	}
	return &info, nil
}

// CheckCertificate triggers a fresh DNS validation check for host.
func (f *FlyClient) CheckCertificate(ctx context.Context, host string) (*CertInfo, error) {
	var info CertInfo
	if err := f.do(ctx, http.MethodPost, f.certPath(host)+"/check", map[string]any{}, &info); err != nil {
		return nil, err
	}
	return &info, nil
}

// DeleteCertificate removes a hostname and its certificates from the app.
func (f *FlyClient) DeleteCertificate(ctx context.Context, host string) error {
	err := f.do(ctx, http.MethodDelete, f.certPath(host), nil, nil)
	if errors.Is(err, ErrCertNotFound) {
		return nil
	}
	return err
}
