package test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"hafijul.dev/gobi/app/filebrowser"
)

func TestConnect(t *testing.T) {
	// Create a mock HTTP server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/login" {
			t.Errorf("Expected to request '/api/login', got: %s", r.URL.Path)
		}
		if r.Method != "POST" {
			t.Errorf("Expected POST request, got: %s", r.Method)
		}
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "mock_token")
	}))
	defer server.Close()

	// Create a new client with the mock server's URL
	client := filebrowser.NewClient(server.URL, "testuser", "testpass", "", false)

	// Attempt to connect
	token, err := client.Connect()
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}

	// Verify the token
	if token != "mock_token" {
		t.Errorf("Expected token 'mock_token', got: %s", token)
	}
	if client.Token != "mock_token" {
		t.Errorf("Expected client.Token 'mock_token', got: %s", client.Token)
	}
}
