package test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"hafijul.dev/gobi/app/filebrowser"
	"hafijul.dev/gopack/app/pkg/logger"
)

func init() {
	logger.Setup()
	logger.SetLogLevel("debug")
}

func TestUpload(t *testing.T) {
	// Map to store uploaded file content for verification
	uploadedFiles := make(map[string]string)
	var mu sync.Mutex

	// Create a mock HTTP server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger.Debugf("Mock Server received request: %s %s", r.Method, r.URL.Path)
		if r.URL.Path == "/api/login" {
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, "mock_token")
			return
		}
		// Mock for Stat call
		if strings.HasPrefix(r.URL.Path, "/api/resources/") && r.Method == "GET" {
			// For simplicity, assume any stat call is for a non-existent path,
			// so the upload logic for creating new files/dirs is tested.
			http.Error(w, "Not Found", http.StatusNotFound)
			return
		}
		// Mock for Upload call
		if strings.HasPrefix(r.URL.Path, "/api/resources/") && r.Method == "POST" {
			err := r.ParseMultipartForm(10 << 20) // 10 MB
			if err != nil {
				http.Error(w, "Failed to parse multipart form", http.StatusBadRequest)
				return
			}
			file, handler, err := r.FormFile("file")
			if err != nil {
				http.Error(w, "Failed to get file from form", http.StatusBadRequest)
				return
			}
			defer file.Close()

			buf := new(strings.Builder)
			_, err = io.Copy(buf, file)
			if err != nil {
				http.Error(w, "Failed to read file content", http.StatusInternalServerError)
				return
			}

			mu.Lock()
			uploadedFiles[r.URL.Path] = buf.String()
			mu.Unlock()

			w.WriteHeader(http.StatusOK)
			fmt.Fprintf(w, "Uploaded %s", handler.Filename)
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

	// Create a temporary directory for local files to upload
	tmpDir, err := os.MkdirTemp("", "upload-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Test case 1: Upload a single file
	localFilePath := filepath.Join(tmpDir, "localfile.txt")
	err = os.WriteFile(localFilePath, []byte("hello upload"), 0644)
	if err != nil {
		t.Fatalf("Failed to create local file: %v", err)
	}

	_, err = client.Upload(localFilePath, "/remote/uploadedfile.txt", false, 1)
	if err != nil {
		t.Fatalf("Upload file failed: %v", err)
	}

	// Verify the uploaded file
	mu.Lock()
	content, ok := uploadedFiles["/api/resources/remote/uploadedfile.txt"]
	mu.Unlock()
	if !ok {
		t.Fatalf("File was not uploaded to the expected path")
	}
	if content != "hello upload" {
		t.Errorf("Expected uploaded content 'hello upload', got '%s'", content)
	}

	// Test case 2: Upload a directory
	localDirPath := filepath.Join(tmpDir, "localdirectory")
	os.Mkdir(localDirPath, 0755)
	os.WriteFile(filepath.Join(localDirPath, "file1.txt"), []byte("dir file 1"), 0644)
	os.WriteFile(filepath.Join(localDirPath, "file2.txt"), []byte("dir file 2"), 0644)

	_, err = client.Upload(localDirPath, "/remote/uploaddir", false, 2)
	if err != nil {
		t.Fatalf("Upload directory failed: %v", err)
	}

	// Verify the uploaded directory
	mu.Lock()
	content1, ok1 := uploadedFiles["/api/resources/remote/uploaddir/file1.txt"]
	content2, ok2 := uploadedFiles["/api/resources/remote/uploaddir/file2.txt"]
	mu.Unlock()

	if !ok1 || !ok2 {
		t.Fatalf("Not all files in the directory were uploaded")
	}
	if content1 != "dir file 1" {
		t.Errorf("Expected content 'dir file 1', got '%s'", content1)
	}
	if content2 != "dir file 2" {
		t.Errorf("Expected content 'dir file 2', got '%s'", content2)
	}
}
