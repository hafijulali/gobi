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
	logger.SetLogLevel("debug")
}

func TestStat(t *testing.T) {
	// Create a mock HTTP server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger.Debugf("Mock Server received request: %s %s", r.Method, r.URL.Path)
		if r.URL.Path == "/api/login" {
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, "mock_token")
			return
		}
		if r.URL.Path == "/api/resources/testfile.txt" && r.Method == "GET" {
			resp := `{"name": "testfile.txt", "isDir": false, "size": 123}`
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, resp)
			return
		}
		if r.URL.Path == "/api/resources/testdir" && r.Method == "GET" {
			resp := `{"name": "testdir", "isDir": true, "size": 0}`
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

	// Test case 1: Stat a file
	fileInfo, err := client.Stat("/testfile.txt")
	if err != nil {
		t.Fatalf("Stat failed for file: %v", err)
	}
	if fileInfo.Name != "testfile.txt" {
		t.Errorf("Expected file name 'testfile.txt', got '%s'", fileInfo.Name)
	}
	if fileInfo.IsDir {
		t.Errorf("Expected file to not be a directory")
	}
	if fileInfo.Size != 123 {
		t.Errorf("Expected file size 123, got %d", fileInfo.Size)
	}

	// Test case 2: Stat a directory
	dirInfo, err := client.Stat("/testdir")
	if err != nil {
		t.Fatalf("Stat failed for directory: %v", err)
	}
	if dirInfo.Name != "testdir" {
		t.Errorf("Expected directory name 'testdir', got '%s'", dirInfo.Name)
	}
	if !dirInfo.IsDir {
		t.Errorf("Expected directory to be a directory")
	}

	// Test case 3: Stat a non-existent file
	_, err = client.Stat("/nonexistent")
	if err == nil {
		t.Errorf("Expected an error when stating a non-existent file, but got nil")
	}
}
