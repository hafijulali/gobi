package filebrowser

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"hafijul.dev/gopack/app/pkg/logger"
)

// Upload uploads a local file or directory to the remote Filebrowser instance.
func (c *Client) Upload(localPath, remotePath string, override bool, concurrent int) ([]string, error) {
	var err error
	localPath, err = requireString(localPath, "local path")
	if err != nil {
		return nil, err
	}
	remotePath, err = requireString(remotePath, "remote path")
	if err != nil {
		return nil, err
	}

	fileInfo, err := os.Stat(localPath)
	if os.IsNotExist(err) {
		return nil, fmt.Errorf("local path does not exist: %s", localPath)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get file info for %s: %w", localPath, err)
	}

	remotePath = strings.TrimPrefix(remotePath, "/")

	if fileInfo.IsDir() {
		remotePath = strings.TrimSuffix(remotePath, "/")
		// Check if the remote path exists and is a directory.
		info, err := c.Stat(remotePath)
		if err == nil && info.IsDir {
			// If remote is a directory, append the local directory name.
			remotePath = remotePath + "/" + filepath.Base(localPath)
		}
		return c.uploadDir(localPath, remotePath, override, concurrent)
	} else if fileInfo.Mode().IsRegular() {
		isRemoteDir := false
		info, err := c.Stat(remotePath)
		if err == nil && info.IsDir {
			isRemoteDir = true
		}

		if isRemoteDir || strings.HasSuffix(remotePath, "/") {
			remotePath = strings.TrimSuffix(remotePath, "/") + "/" + filepath.Base(localPath)
		}

		resource, err := c.uploadFile(localPath, remotePath, override)
		if err != nil {
			return nil, err
		}
		return []string{resource}, nil
	}
	return nil, fmt.Errorf("local path is not a file or directory: %s", localPath)
}

func (c *Client) uploadFile(localPath, remotePath string, override bool) (string, error) {
	file, err := os.Open(localPath)
	if err != nil {
		return "", fmt.Errorf("failed to open local file %s: %w", localPath, err)
	}
	defer file.Close()

	resourceAPI := c.ResourcesAPIURL + "/" + remotePath

	var requestBody bytes.Buffer
	writer := multipart.NewWriter(&requestBody)

	part, err := writer.CreateFormFile("file", filepath.Base(localPath))
	if err != nil {
		return "", fmt.Errorf("failed to create form file: %w", err)
	}
	_, err = io.Copy(part, file)
	if err != nil {
		return "", fmt.Errorf("failed to copy file content to form: %w", err)
	}
	writer.Close()

	req, err := http.NewRequest(http.MethodPost, resourceAPI, &requestBody)
	if err != nil {
		return "", fmt.Errorf("failed to create upload request: %w", err)
	}

	headers := c.getHeaders(map[string]string{
		"Content-Type": writer.FormDataContentType(),
	})
	req.Header = headers

	q := req.URL.Query()
	if override {
		q.Add("override", "true")
	} else {
		q.Add("override", "false")
	}
	req.URL.RawQuery = q.Encode()

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to perform upload request: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	logger.Debugf("Filebrowser Upload API raw response: %s", string(bodyBytes))
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("upload failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}
	return resourceAPI, nil
}

func (c *Client) uploadDir(localPath, remotePath string, override bool, concurrent int) ([]string, error) {
	var uploadedResources []string
	var wg sync.WaitGroup
	errChan := make(chan error, 1) // Buffer 1 to prevent goroutine leak if main goroutine exits early
	resourceChan := make(chan string, concurrent)
	sem := make(chan struct{}, concurrent) // Semaphore to limit concurrency

	filepath.Walk(localPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}

		relPath, err := filepath.Rel(localPath, path)
		if err != nil {
			return err
		}
		remoteFilePath := filepath.Join(remotePath, relPath)

		wg.Add(1)
		sem <- struct{}{} // Acquire a slot
		go func(p, rp string) {
			defer wg.Done()
			defer func() { <-sem }() // Release the slot

			resource, uploadErr := c.uploadFile(p, rp, override)
			if uploadErr != nil {
				select {
				case errChan <- uploadErr:
				default:
				}
				return
			}
			resourceChan <- resource
		}(path, remoteFilePath)

		return nil
	})

	go func() {
		wg.Wait()
		close(errChan)
		close(resourceChan)
	}()

	for err := range errChan {
		return nil, err // Return the first error encountered
	}

	for res := range resourceChan {
		uploadedResources = append(uploadedResources, res)
	}

	return uploadedResources, nil
}
