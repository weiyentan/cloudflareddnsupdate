// Package cloudflare provides a minimal client for the Cloudflare API v4
// DNS records endpoints, using only the standard library.
package cloudflare

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// BaseURL is the Cloudflare API v4 base URL. It is exported so that tests can
// override it with a local httptest server.
var BaseURL = "https://api.cloudflare.com/client/v4"

// dnsRecord represents a DNS record as returned by the Cloudflare API.
type dnsRecord struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Content string `json:"content"`
}

// apiResponse represents the standard Cloudflare API response envelope for
// list endpoints.
type apiResponse struct {
	Success bool        `json:"success"`
	Errors  []apiError  `json:"errors"`
	Result  []dnsRecord `json:"result"`
}

// apiResponseSingle is like apiResponse but with a single result object for
// create / update endpoints.
type apiResponseSingle struct {
	Success bool           `json:"success"`
	Errors  []apiError     `json:"errors"`
	Result  json.RawMessage `json:"result"`
}

// apiError represents a Cloudflare API error detail.
type apiError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// GetCurrentRecordIP queries the Cloudflare API for a DNS record matching the
// given name and type within the specified zone. It returns the record's
// current content (IP address) and its Cloudflare record ID. If no matching
// record is found, both the IP and ID are returned as empty strings with no
// error (the caller should treat this as "record doesn't exist").
func GetCurrentRecordIP(apiToken, zoneID, recordName, recordType string) (string, string, error) {
	url := fmt.Sprintf("%s/zones/%s/dns_records?type=%s&name=%s",
		BaseURL, zoneID, recordType, recordName)

	body, err := cloudflareRequest(http.MethodGet, url, apiToken, nil)
	if err != nil {
		return "", "", fmt.Errorf("querying DNS record %s (%s): %w", recordName, recordType, err)
	}

	var resp apiResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return "", "", fmt.Errorf("parsing API response: %w", err)
	}

	if !resp.Success {
		return "", "", cloudflareErrors(resp.Errors)
	}

	if len(resp.Result) == 0 {
		return "", "", nil // record does not exist
	}

	// Take the first matching record.
	rec := resp.Result[0]
	return rec.Content, rec.ID, nil
}

// UpdateRecord updates an existing DNS record's content (IP) via a PUT
// request to the Cloudflare API.
func UpdateRecord(apiToken, zoneID, recordID, recordName, recordType, ip string) error {
	url := fmt.Sprintf("%s/zones/%s/dns_records/%s",
		BaseURL, zoneID, recordID)

	payload := map[string]interface{}{
		"type":    recordType,
		"name":    recordName,
		"content": ip,
		"ttl":     1,
		"proxied": false,
	}

	body, err := cloudflareRequest(http.MethodPut, url, apiToken, payload)
	if err != nil {
		return fmt.Errorf("updating DNS record %s (%s): %w", recordName, recordType, err)
	}

	var resp apiResponseSingle
	if err := json.Unmarshal(body, &resp); err != nil {
		return fmt.Errorf("parsing API response: %w", err)
	}

	if !resp.Success {
		return cloudflareErrors(resp.Errors)
	}

	return nil
}

// CreateRecord creates a new DNS record via a POST request to the Cloudflare
// API.
func CreateRecord(apiToken, zoneID, recordName, recordType, ip string) error {
	url := fmt.Sprintf("%s/zones/%s/dns_records",
		BaseURL, zoneID)

	payload := map[string]interface{}{
		"type":    recordType,
		"name":    recordName,
		"content": ip,
		"ttl":     1,
		"proxied": false,
	}

	body, err := cloudflareRequest(http.MethodPost, url, apiToken, payload)
	if err != nil {
		return fmt.Errorf("creating DNS record %s (%s): %w", recordName, recordType, err)
	}

	var resp apiResponseSingle
	if err := json.Unmarshal(body, &resp); err != nil {
		return fmt.Errorf("parsing API response: %w", err)
	}

	if !resp.Success {
		return cloudflareErrors(resp.Errors)
	}

	return nil
}

// cloudflareRequest is a helper that builds and executes an HTTP request to
// the Cloudflare API with the given method, URL, bearer token, and optional
// JSON body. It returns the raw response body.
func cloudflareRequest(method, url, token string, body interface{}) ([]byte, error) {
	var bodyReader io.Reader

	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshalling request body: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sending request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}

// cloudflareErrors formats Cloudflare API errors into a single error.
func cloudflareErrors(errs []apiError) error {
	if len(errs) == 0 {
		return fmt.Errorf("API reported failure with no error details")
	}
	var msgs []string
	for _, e := range errs {
		msgs = append(msgs, fmt.Sprintf("[%d] %s", e.Code, e.Message))
	}
	return fmt.Errorf("API errors: %v", msgs)
}
