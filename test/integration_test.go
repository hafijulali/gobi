//go:build integration

package test

import (
	"os"
	"path"
	"path/filepath"
	"testing"
	"time"

	"github.com/spf13/viper"
	"hafijul.dev/gobi/app/filebrowser"
	"hafijul.dev/gopack/app/pkg/logger"
)

var integrationClient *filebrowser.Client

func setupIntegrationTest(t *testing.T) {
	logger.Setup()
	logger.SetLogLevel("debug")

	viper.SetConfigFile("../.env")
	if err := viper.ReadInConfig(); err != nil {
		t.Fatalf("Failed to read .env file: %v", err)
	}

	host := viper.GetString("GOBI_HOST")
	username := viper.GetString("GOBI_USERNAME")
	password := viper.GetString("GOBI_PASSWORD")

	if host == "" || username == "" || password == "" {
		t.Skip("Skipping integration tests: GOBI_HOST, GOBI_USERNAME, and GOBI_PASSWORD must be set in .env file")
	}

	integrationClient = filebrowser.NewClient(host, username, password, "", false)
	_, err := integrationClient.Connect()
	if err != nil {
		t.Fatalf("Failed to connect to filebrowser: %v", err)
	}
}

func TestIntegration(t *testing.T) {
	setupIntegrationTest(t)

	baseDir := viper.GetString("GOBI_TEST_DIR")
	if baseDir == "" {
		baseDir = "/"
	}

	// Create a unique directory for this test run
	testDirName := "gobi-test-" + time.Now().Format("20060102150405")
	remoteTestDir := path.Join(baseDir, testDirName)

	// Create the remote test directory
	// There is no "mkdir" command, so we upload a dummy file to create the directory
	dummyLocalFile, _ := os.CreateTemp("", "dummy")
	dummyLocalFile.WriteString("dummy")
	dummyLocalFile.Close()
	defer os.Remove(dummyLocalFile.Name())

	_, err := integrationClient.Upload(dummyLocalFile.Name(), remoteTestDir+"/dummy.txt", false, 1)
	if err != nil {
		t.Fatalf("Failed to create remote test directory: %v", err)
	}
	t.Logf("Created remote test directory: %s", remoteTestDir)

	// Cleanup the remote test directory at the end
	defer func() {
		_, err := integrationClient.Delete(remoteTestDir)
		if err != nil {
			t.Errorf("Failed to delete remote test directory: %v", err)
		}
		t.Logf("Deleted remote test directory: %s", remoteTestDir)
	}()

	// Run the sub-tests
	t.Run("FileUpload", func(t *testing.T) { testFileUpload(t, remoteTestDir) })
	t.Run("DirectoryUpload", func(t *testing.T) { testDirectoryUpload(t, remoteTestDir) })
}

func testFileUpload(t *testing.T, remoteTestDir string) {
	// Create a dummy local file
	localFile, err := os.CreateTemp("", "upload-test-*.txt")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(localFile.Name())
	localFile.WriteString("hello integration test")
	localFile.Close()

	// Upload the file
	remoteFilePath := remoteTestDir + "/" + filepath.Base(localFile.Name())
	_, err = integrationClient.Upload(localFile.Name(), remoteFilePath, false, 1)
	if err != nil {
		t.Fatalf("Failed to upload file: %v", err)
	}

	// List to verify
	items, err := integrationClient.List(remoteTestDir)
	if err != nil {
		t.Fatalf("Failed to list remote directory: %v", err)
	}
	found := false
	for _, item := range items {
		if item.(filebrowser.FileItem).Name == filepath.Base(localFile.Name()) {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("Uploaded file not found in remote directory")
	}

	// Download the file
	downloadedFilePath := localFile.Name() + ".downloaded"
	_, err = integrationClient.Download(downloadedFilePath, remoteFilePath)
	if err != nil {
		t.Fatalf("Failed to download file: %v", err)
	}
	defer os.Remove(downloadedFilePath)

	// Verify content
	content, err := os.ReadFile(downloadedFilePath)
	if err != nil {
		t.Fatalf("Failed to read downloaded file: %v", err)
	}
	if string(content) != "hello integration test" {
		t.Errorf("Downloaded file content does not match")
	}

	// Delete the file
	_, err = integrationClient.Delete(remoteFilePath)
	if err != nil {
		t.Fatalf("Failed to delete remote file: %v", err)
	}
}

func testDirectoryUpload(t *testing.T, remoteTestDir string) {
	// Create a dummy local directory
	localDir, err := os.MkdirTemp("", "upload-dir-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(localDir)
	os.WriteFile(filepath.Join(localDir, "f1.txt"), []byte("one"), 0644)
	os.WriteFile(filepath.Join(localDir, "f2.txt"), []byte("two"), 0644)

	// Upload the directory
	remoteDirPath := remoteTestDir + "/uploaddir"
	_, err = integrationClient.Upload(localDir, remoteDirPath, false, 2)
	if err != nil {
		t.Fatalf("Failed to upload directory: %v", err)
	}

	// List to verify
	items, err := integrationClient.List(remoteDirPath)
	if err != nil {
		t.Fatalf("Failed to list remote directory: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("Expected 2 items in uploaded directory, got %d", len(items))
	}

	// Download the directory
	downloadedDirPath := localDir + ".downloaded"
	_, err = integrationClient.Download(downloadedDirPath, remoteDirPath)
	if err != nil {
		t.Fatalf("Failed to download directory: %v", err)
	}
	defer os.RemoveAll(downloadedDirPath)

	// Verify content
	c1, err := os.ReadFile(filepath.Join(downloadedDirPath, "f1.txt"))
	if err != nil || string(c1) != "one" {
		t.Errorf("Downloaded directory content f1.txt does not match")
	}
	c2, err := os.ReadFile(filepath.Join(downloadedDirPath, "f2.txt"))
	if err != nil || string(c2) != "two" {
		t.Errorf("Downloaded directory content f2.txt does not match")
	}

	// Delete the directory
	_, err = integrationClient.Delete(remoteDirPath)
	if err != nil {
		t.Fatalf("Failed to delete remote directory: %v", err)
	}
}
