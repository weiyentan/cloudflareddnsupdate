package provider

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetPublicIPSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "1.2.3.4\n")
	}))
	defer server.Close()

	ip, err := GetPublicIP(server.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ip != "1.2.3.4" {
		t.Errorf("ip = %q, want %q", ip, "1.2.3.4")
	}
}

func TestGetPublicIPv6(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "2001:db8::1")
	}))
	defer server.Close()

	ip, err := GetPublicIP(server.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ip != "2001:db8::1" {
		t.Errorf("ip = %q, want %q", ip, "2001:db8::1")
	}
}

func TestGetPublicIPWhitespace(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "  1.2.3.4  \n\n")
	}))
	defer server.Close()

	ip, err := GetPublicIP(server.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ip != "1.2.3.4" {
		t.Errorf("ip = %q, want %q", ip, "1.2.3.4")
	}
}

func TestGetPublicIPHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	_, err := GetPublicIP(server.URL)
	if err == nil {
		t.Fatal("expected error for 500 status, got nil")
	}
}

func TestGetPublicIPNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	_, err := GetPublicIP(server.URL)
	if err == nil {
		t.Fatal("expected error for 404 status, got nil")
	}
}

func TestGetPublicIPEmptyBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// write nothing — empty body
	}))
	defer server.Close()

	_, err := GetPublicIP(server.URL)
	if err == nil {
		t.Fatal("expected error for empty body, got nil")
	}
}

func TestGetPublicIPInvalidURL(t *testing.T) {
	_, err := GetPublicIP("://invalid-url")
	if err == nil {
		t.Fatal("expected error for invalid URL, got nil")
	}
}
