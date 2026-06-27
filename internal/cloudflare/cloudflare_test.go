package cloudflare

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

const testToken = "test-api-token"
const testZoneID = "test-zone-id"

func TestGetCurrentRecordIPFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+testToken {
			t.Errorf("missing or wrong Authorization header")
		}
		resp := apiResponse{
			Success: true,
			Result: []dnsRecord{
				{ID: "rec-123", Name: "home.example.com", Type: "A", Content: "1.2.3.4"},
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	origBase := BaseURL
	BaseURL = server.URL
	defer func() { BaseURL = origBase }()

	ip, id, err := GetCurrentRecordIP(testToken, testZoneID, "home.example.com", "A")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ip != "1.2.3.4" {
		t.Errorf("ip = %q, want %q", ip, "1.2.3.4")
	}
	if id != "rec-123" {
		t.Errorf("id = %q, want %q", id, "rec-123")
	}
}

func TestGetCurrentRecordIPNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := apiResponse{Success: true, Result: []dnsRecord{}}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	origBase := BaseURL
	BaseURL = server.URL
	defer func() { BaseURL = origBase }()

	ip, id, err := GetCurrentRecordIP(testToken, testZoneID, "missing.example.com", "A")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ip != "" {
		t.Errorf("ip = %q, want empty string", ip)
	}
	if id != "" {
		t.Errorf("id = %q, want empty string", id)
	}
}

func TestGetCurrentRecordIPAuthError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		resp := apiResponse{
			Success: false,
			Errors:  []apiError{{Code: 10000, Message: "Authentication error"}},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	origBase := BaseURL
	BaseURL = server.URL
	defer func() { BaseURL = origBase }()

	_, _, err := GetCurrentRecordIP(testToken, testZoneID, "home.example.com", "A")
	if err == nil {
		t.Fatal("expected auth error, got nil")
	}
}

func TestUpdateRecordSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("expected PUT, got %s", r.Method)
		}
		resp := apiResponseSingle{Success: true}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	origBase := BaseURL
	BaseURL = server.URL
	defer func() { BaseURL = origBase }()

	err := UpdateRecord(testToken, testZoneID, "rec-123", "home.example.com", "A", "5.6.7.8")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUpdateRecordAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := apiResponseSingle{
			Success: false,
			Errors:  []apiError{{Code: 1001, Message: "Invalid record ID"}},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	origBase := BaseURL
	BaseURL = server.URL
	defer func() { BaseURL = origBase }()

	err := UpdateRecord(testToken, testZoneID, "bad-id", "home.example.com", "A", "5.6.7.8")
	if err == nil {
		t.Fatal("expected API error, got nil")
	}
}

func TestCreateRecordSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		resp := apiResponseSingle{Success: true}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	origBase := BaseURL
	BaseURL = server.URL
	defer func() { BaseURL = origBase }()

	err := CreateRecord(testToken, testZoneID, "new.example.com", "A", "1.2.3.4")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCreateRecordAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := apiResponseSingle{
			Success: false,
			Errors:  []apiError{{Code: 1004, Message: "DNS record already exists"}},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	origBase := BaseURL
	BaseURL = server.URL
	defer func() { BaseURL = origBase }()

	err := CreateRecord(testToken, testZoneID, "existing.example.com", "A", "1.2.3.4")
	if err == nil {
		t.Fatal("expected API error, got nil")
	}
}
