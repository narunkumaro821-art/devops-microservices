package service

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type Upstream interface {
	Fetch(ctx context.Context, message string) (Document, error)
}

type HTTPSUpstream struct {
	URL    string
	CAFile string
}

func (u HTTPSUpstream) Fetch(ctx context.Context, message string) (Document, error) {
	var doc Document

	parsed, err := url.Parse(u.URL)
	if err != nil {
		return doc, fmt.Errorf("invalid upstream URL: %w", err)
	}

	if parsed.Scheme != "https" || parsed.Hostname() == "" ||
		parsed.User != nil || parsed.RawQuery != "" ||
		parsed.Fragment != "" || (parsed.Path != "" && parsed.Path != "/") {
		return doc, fmt.Errorf("upstream must be a valid HTTPS service URL")
	}

	if len(message) > 4096 {
		return doc, fmt.Errorf("message is too long")
	}

	// Read the public CA certificate.
	caPEM, err := os.ReadFile(u.CAFile)
	if err != nil {
		return doc, fmt.Errorf("read CA certificate: %w", err)
	}

	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(caPEM) {
		return doc, fmt.Errorf("invalid CA certificate")
	}

	// Configure TLS with certificate verification.
	transport := &http.Transport{
		Proxy:                  nil,
		MaxResponseHeaderBytes: 16 * 1024,
		TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS13,
			RootCAs:    roots,
			ServerName: parsed.Hostname(),
		},
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   3 * time.Second,
		CheckRedirect: func(
			req *http.Request,
			via []*http.Request,
		) error {
			return http.ErrUseLastResponse
		},
	}

	defer transport.CloseIdleConnections()

	// Add the dynamic message to the upstream URL.
	upstreamURL := *parsed
	query := upstreamURL.Query()

	if message != "" {
		query.Set("message", message)
	}

	upstreamURL.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		upstreamURL.String(),
		nil,
	)
	if err != nil {
		return doc, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return doc, fmt.Errorf("upstream HTTPS request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return doc, fmt.Errorf("unexpected upstream status: %d", resp.StatusCode)
	}

	contentType := strings.ToLower(
		strings.TrimSpace(strings.Split(resp.Header.Get("Content-Type"), ";")[0]),
	)

	if contentType != "application/json" {
		return doc, fmt.Errorf("upstream did not return JSON")
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024+1))
	if err != nil {
		return doc, fmt.Errorf("read upstream response: %w", err)
	}

	if len(body) > 64*1024 {
		return doc, fmt.Errorf("upstream response too large")
	}

	if err := json.Unmarshal(body, &doc); err != nil {
		return doc, fmt.Errorf("decode upstream JSON: %w", err)
	}

	if strings.TrimSpace(doc.ID) == "" ||
		!strings.Contains(string(body), `"id"`) ||
		!strings.Contains(string(body), `"message"`) {
		return doc, fmt.Errorf("missing upstream fields")
	}

	return doc, nil
}
