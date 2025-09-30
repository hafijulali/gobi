package filebrowser

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Delete deletes a remote file or directory.
func (c *Client) Delete(remotePath string) ([]string, error) {
	var err error
	remotePath, err = requireString(remotePath, "path")
	if err != nil {
		return nil, err
	}

	remotePath = strings.TrimPrefix(remotePath, "/")
	resourceAPI := c.ResourcesAPIURL + "/" + remotePath

	req, err := http.NewRequest(http.MethodDelete, resourceAPI, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create delete request: %w", err)
	}

	headers := c.getHeaders(nil)
	req.Header = headers

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to perform delete request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("delete failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	return []string{resourceAPI}, nil
}
