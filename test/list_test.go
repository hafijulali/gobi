package test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"hafijul.dev/gobi/app/filebrowser"
	"hafijul.dev/gopack/app/pkg/logger"
)

func init() {
	logger.Setup()
	logger.SetLogLevel("debug") // Set log level to debug to see raw responses
}

func TestList(t *testing.T) {
	// Create a mock HTTP server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger.Debugf("Mock Server received request: %s %s", r.Method, r.URL.Path)
		if r.URL.Path == "/api/login" {
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, "mock_token")
			return
		}
		if r.URL.Path == "/api/resources/DATA" && r.Method == "GET" {
			resp := `{
				"name": "DATA",
				"isDir": true,
				"items": [
					{"name": "file1.txt", "isDir": false, "size": 100},
					{"name": "dir1", "isDir": true, "size": 0}
				]
			}`
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, resp)
			return
		}
		http.Error(w, "Not Found", http.StatusNotFound)
	}))
	defer server.Close()

	// Create a new client with the mock server's URL
	client := filebrowser.NewClient(server.URL, "testuser", "testpass", "", false)
	_, err := client.Connect()
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}

	// Call the List function
	res, err := client.List("/DATA")
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}

	// Verify the results
	if len(res) != 2 {
		t.Fatalf("Expected 2 items, got %d", len(res))
	}

	// Check the first item
	item1, ok := res[0].(filebrowser.FileItem)
	if !ok {
		t.Fatalf("Failed to cast first item to FileItem")
	}
	if item1.Name != "file1.txt" {
		t.Errorf("Expected first item name to be 'file1.txt', got '%s'", item1.Name)
	}
	if item1.IsDir {
		t.Errorf("Expected first item to be a file, but it's a directory")
	}

	// Check the second item
	item2, ok := res[1].(filebrowser.FileItem)
	if !ok {
		t.Fatalf("Failed to cast second item to FileItem")
	}
	if item2.Name != "dir1" {
		t.Errorf("Expected second item name to be 'dir1', got '%s'", item2.Name)
	}
	if !item2.IsDir {
		t.Errorf("Expected second item to be a directory, but it's a file")
	}
}
