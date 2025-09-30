package test

import (
	"archive/zip"
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"hafijul.dev/gobi/app/filebrowser"
	"hafijul.dev/gopack/app/pkg/logger"
)

func init() {
	logger.Setup()
	logger.SetLogLevel("debug")
}

func TestDownload(t *testing.T) {
	// Create a mock zip archive in memory
	zipBuf := new(bytes.Buffer)
	zipWriter := zip.NewWriter(zipBuf)
	f1, _ := zipWriter.Create("testdir/file1.txt")
	f1.Write([]byte("hello"))
	f2, _ := zipWriter.Create("testdir/file2.txt")
	f2.Write([]byte("world"))
	zipWriter.Close()
	zipData := zipBuf.Bytes()

	// Create a mock HTTP server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger.Debugf("Mock Server received request: %s %s", r.Method, r.URL.Path)
		if r.URL.Path == "/api/login" {
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, "mock_token")
			return
		}
		// Mock for Stat call
		if r.URL.Path == "/api/resources/remotedir" && r.Method == "GET" {
			resp := `{"name": "remotedir", "isDir": true, "size": 0}`
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, resp)
			return
		}
		// Mock for Download call (directory)
		if r.URL.Path == "/api/raw/remotedir" && r.URL.Query().Get("algo") == "zip" {
			w.Header().Set("Content-Type", "application/zip")
			w.WriteHeader(http.StatusOK)
			w.Write(zipData)
			return
		}
		// Mock for Stat call (file)
		if r.URL.Path == "/api/resources/remotefile.txt" && r.Method == "GET" {
			resp := `{"name": "remotefile.txt", "isDir": false, "size": 11}`
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, resp)
			return
		}
		// Mock for Download call (file)
		if r.URL.Path == "/api/raw/remotefile.txt" {
			w.Header().Set("Content-Type", "text/plain")
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, "hello world")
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

	// Create a temporary directory for downloads
	tmpDir, err := os.MkdirTemp("", "download-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Test case 1: Download a directory
	_, err = client.Download(tmpDir, "/remotedir")
	if err != nil {
		t.Fatalf("Download directory failed: %v", err)
	}

	// Verify the downloaded directory contents
	content1, err := os.ReadFile(filepath.Join(tmpDir, "remotedir", "testdir", "file1.txt"))
	if err != nil {
		t.Fatalf("Failed to read downloaded file1.txt: %v", err)
	}
	if string(content1) != "hello" {
		t.Errorf("Expected file1.txt content 'hello', got '%s'", string(content1))
	}
	content2, err := os.ReadFile(filepath.Join(tmpDir, "remotedir", "testdir", "file2.txt"))
	if err != nil {
		t.Fatalf("Failed to read downloaded file2.txt: %v", err)
	}
	if string(content2) != "world" {
		t.Errorf("Expected file2.txt content 'world', got '%s'", string(content2))
	}

	// Test case 2: Download a single file
	localFilePath := filepath.Join(tmpDir, "localfile.txt")
	_, err = client.Download(localFilePath, "/remotefile.txt")
	if err != nil {
		t.Fatalf("Download file failed: %v", err)
	}

	// Verify the downloaded file content
	fileContent, err := os.ReadFile(localFilePath)
	if err != nil {
		t.Fatalf("Failed to read downloaded localfile.txt: %v", err)
	}
	if string(fileContent) != "hello world" {
		t.Errorf("Expected localfile.txt content 'hello world', got '%s'", string(fileContent))
	}
}
