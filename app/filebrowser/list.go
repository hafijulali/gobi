package filebrowser

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"hafijul.dev/gopack/app/pkg/logger"
)

// List lists the contents of a remote directory.
func (c *Client) List(remotePath string) ([]interface{}, error) {
	var err error
	remotePath, err = requireString(remotePath, "path")
	if err != nil {
		return nil, err
	}

	remotePath = strings.TrimPrefix(remotePath, "/")
	resourceAPI := c.ResourcesAPIURL + "/" + remotePath

	req, err := http.NewRequest(http.MethodGet, resourceAPI, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create list request: %w", err)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to perform list request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("list failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	logger.Debugf("Filebrowser List API raw response: %s", string(bodyBytes))

	var listingResponse ListingResponse
	err = json.NewDecoder(bytes.NewBuffer(bodyBytes)).Decode(&listingResponse)
	if err != nil {
		return nil, fmt.Errorf("failed to decode list response: %w", err)
	}

	// Convert []FileItem to []interface{} for the return type
	result := make([]interface{}, len(listingResponse.Items))
	for i, item := range listingResponse.Items {
		result[i] = item
	}

	return result, nil
}
