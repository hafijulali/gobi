package filebrowser

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strings"
	"time"
)

// Client represents the Filebrowser API client.
type Client struct {
	Host            string
	Username        string
	Password        string
	Recaptcha       string
	Insecure        bool
	Token           string
	APIURL          string
	LoginAPIURL     string
	ResourcesAPIURL string
	RawAPIURL       string
	HTTPClient      *http.Client
}

// NewClient creates and initializes a new Filebrowser client.
func NewClient(host, username, password, recaptcha string, insecure bool) *Client {
	apiURL := getAPIURL(host)
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: insecure},
	}
	jar, err := cookiejar.New(nil)
	if err != nil {
		// Handle error, though New should not fail with nil options
		panic(err)
	}
	httpClient := &http.Client{
		Timeout:   10 * time.Minute,
		Transport: tr,
		Jar:       jar,
	}

	return &Client{
		Host:            host,
		Username:        username,
		Password:        password,
		Recaptcha:       recaptcha,
		Insecure:        insecure,
		APIURL:          apiURL,
		LoginAPIURL:     apiURL + "/login",
		ResourcesAPIURL: apiURL + "/resources",
		RawAPIURL:       apiURL + "/raw",
		HTTPClient:      httpClient,
	}
}

func getAPIURL(rawURL string) string {
	rawURL = strings.TrimSuffix(rawURL, "/")
	if !strings.HasSuffix(rawURL, "/api") {
		rawURL += "/api"
	}
	return rawURL
}

func requireString(value, name string) (string, error) {
	if value == "" {
		return "", fmt.Errorf("the %s is required", name)
	}
	return strings.TrimSpace(value), nil
}

// Connect performs a login request to the Filebrowser instance and stores the authentication token.
func (c *Client) Connect() (string, error) {
	loginData := map[string]string{
		"username":  c.Username,
		"password":  c.Password,
		"recaptcha": c.Recaptcha,
	}
	jsonData, err := json.Marshal(loginData)
	if err != nil {
		return "", fmt.Errorf("failed to marshal login data: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, c.LoginAPIURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create login request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to perform login request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("login failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	tokenBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read login response body: %w", err)
	}
	c.Token = string(tokenBytes)

	// Explicitly set the auth cookie
	cookie := &http.Cookie{
		Name:  "auth",
		Value: c.Token,
		Path:  "/",
		// Domain:  c.Host, // This might need to be adjusted based on the actual domain
		HttpOnly: true,
		Secure:   true,
		Expires:  time.Now().Add(24 * time.Hour), // Set an appropriate expiration
	}
	loginURL, _ := url.Parse(c.LoginAPIURL)
	c.HTTPClient.Jar.SetCookies(loginURL, []*http.Cookie{cookie})

	return c.Token, nil
}

func (c *Client) getHeaders(extras map[string]string) http.Header {
	headers := make(http.Header)
	if c.Token != "" {
		headers.Set("X-Auth", c.Token)
		headers.Set("Authorization", "Bearer "+c.Token)
		headers.Set("Referer", c.Host+"/files/")
	}
	for key, value := range extras {
		headers.Set(key, value)
	}
	return headers
}

func isDir(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.IsDir()
}
