package filebrowser

import (
	"archive/zip"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"hafijul.dev/gopack/app/pkg/logger"
)

// Download downloads a remote file or directory to the local filesystem.
func (c *Client) Download(localPath, remotePath string) ([]string, error) {
	var err error
	localPath, err = requireString(localPath, "local path")
	if err != nil {
		return nil, err
	}
	remotePath, err = requireString(remotePath, "remote path")
	if err != nil {
		return nil, err
	}

	return c.downloadZip(localPath, remotePath)
}

func (c *Client) downloadZip(localPath, remotePath string) ([]string, error) {
	remotePath = strings.TrimPrefix(remotePath, "/")
	rawAPI := c.RawAPIURL + "/" + remotePath
	req, err := http.NewRequest(http.MethodGet, rawAPI, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create download request: %w", err)
	}

	headers := c.getHeaders(nil)
	req.Header = headers

	q := req.URL.Query()
	q.Add("algo", "zip")
	req.URL.RawQuery = q.Encode()

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to perform download request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		logger.Debugf("Filebrowser Download API raw error response: %s", string(bodyBytes))
		return nil, fmt.Errorf("download failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	// Determine if localPath is a directory or a filename
	var destDir string
	var destFile string

	// Check if remote is a directory
	isRemoteDir := false
	info, err := c.Stat(remotePath)
	if err == nil && info.IsDir {
		isRemoteDir = true
	}

	fileInfo, err := os.Stat(localPath)
	if err == nil && fileInfo.IsDir() {
		// localPath is an existing directory
		if isRemoteDir {
			destDir = filepath.Join(localPath, filepath.Base(remotePath))
		} else {
			destDir = localPath
		}
		destFile = filepath.Join(localPath, filepath.Base(remotePath))
	} else {
		// localPath is a file path
		destDir = filepath.Dir(localPath)
		destFile = localPath
	}

	// Create destination directory if it doesn't exist
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create local directory %s: %w", destDir, err)
	}

	// Create a temporary file to store the downloaded content
	tmpFile, err := os.CreateTemp("", "filebrowser-download-*.tmp")
	if err != nil {
		return nil, fmt.Errorf("failed to create temporary file: %w", err)
	}
	defer os.Remove(tmpFile.Name()) // Clean up the temporary file
	defer tmpFile.Close()

	_, err = io.Copy(tmpFile, resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to write downloaded content to temporary file: %w", err)
	}

	// Try to open the temporary file as a zip archive
	zipReader, err := zip.OpenReader(tmpFile.Name())
	if err != nil {
		// If it's not a zip file, assume it's a single file download
		// In this case, the content-type might not be application/zip
		// We'll try to save it directly
		if strings.Contains(resp.Header.Get("Content-Type"), "application/zip") {
			return nil, fmt.Errorf("failed to open zip file: %w", err)
		}

		// Save the single file
		outFile, err := os.Create(destFile)
		if err != nil {
			return nil, fmt.Errorf("failed to create local file %s: %w", destFile, err)
		}
		defer outFile.Close()

		// Re-open the temp file to copy its content
		tmpFileForCopy, err := os.Open(tmpFile.Name())
		if err != nil {
			return nil, fmt.Errorf("failed to re-open temporary file for copying: %w", err)
		}
		defer tmpFileForCopy.Close()

		_, err = io.Copy(outFile, tmpFileForCopy)
		if err != nil {
			return nil, fmt.Errorf("failed to copy downloaded file to %s: %w", destFile, err)
		}
		return []string{destFile}, nil
	}
	defer zipReader.Close()

	var downloadedFiles []string
	for _, file := range zipReader.File {
		filePath := filepath.Join(destDir, file.Name)
		if file.FileInfo().IsDir() {
			os.MkdirAll(filePath, file.Mode())
			continue
		}

		if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
			return nil, fmt.Errorf("failed to create directory for %s: %w", filePath, err)
		}

		outFile, err := os.OpenFile(filePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, file.Mode())
		if err != nil {
			return nil, fmt.Errorf("failed to create local file %s: %w", filePath, err)
		}
		defer outFile.Close()

		rc, err := file.Open()
		if err != nil {
			return nil, fmt.Errorf("failed to open file in zip %s: %w", file.Name, err)
		}
		defer rc.Close()

		_, err = io.Copy(outFile, rc)
		if err != nil {
			return nil, fmt.Errorf("failed to copy content from zip to %s: %w", filePath, err)
		}
		downloadedFiles = append(downloadedFiles, filePath)
	}

	return downloadedFiles, nil
}
