package filebrowser

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"hafijul.dev/gopack/app/pkg/logger"
)

// Stat retrieves information about a remote file or directory.
func (c *Client) Stat(remotePath string) (*FileItem, error) {
	var err error
	remotePath, err = requireString(remotePath, "path")
	if err != nil {
		return nil, err
	}

	remotePath = strings.TrimPrefix(remotePath, "/")
	resourceAPI := c.ResourcesAPIURL + "/" + remotePath

	req, err := http.NewRequest(http.MethodGet, resourceAPI, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create stat request: %w", err)
	}

	headers := c.getHeaders(nil)
	req.Header = headers

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to perform stat request: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	logger.Debugf("Filebrowser Stat API raw response: %s", string(bodyBytes))

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("stat failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var fileItem FileItem
	if err := json.Unmarshal(bodyBytes, &fileItem); err != nil {
		return nil, fmt.Errorf("failed to unmarshal stat response: %w", err)
	}

	return &fileItem, nil
}
