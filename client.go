package gorcure

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/eddyjj92/gorcure/contracts"
)

// Client publishes updates to a Mercure hub over HTTP.
type Client struct {
	publishURL string
	token      string
	http       *http.Client
}

// NewClient builds a publisher from the resolved configuration. The publisher JWT
// is minted once (granting publish on all topics) and reused for every request.
func NewClient(cfg Config) (*Client, error) {
	token := cfg.PublisherJWT
	// When no pre-signed token is provided, mint one from the shared key.
	if !looksLikeJWT(token) {
		minted, err := generatePublisherJWT(cfg.PublisherJWT, cfg.JWTAlg, []string{"*"})
		if err != nil {
			return nil, err
		}
		token = minted
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	if cfg.Insecure {
		transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	}

	return &Client{
		publishURL: cfg.PublishURL,
		token:      token,
		http:       &http.Client{Timeout: 10 * time.Second, Transport: transport},
	}, nil
}

// Publish sends data to a single topic. Non-string data is JSON-encoded.
func (c *Client) Publish(topic string, data any) (string, error) {
	encoded, err := encodeData(data)
	if err != nil {
		return "", err
	}

	return c.PublishUpdate(contracts.Update{Topics: []string{topic}, Data: encoded})
}

// PublishUpdate posts a fully described update and returns the hub-assigned event id.
func (c *Client) PublishUpdate(update contracts.Update) (string, error) {
	if len(update.Topics) == 0 {
		return "", fmt.Errorf("gorcure: at least one topic is required")
	}

	form := url.Values{}
	for _, t := range update.Topics {
		form.Add("topic", t)
	}
	form.Set("data", update.Data)
	if update.Private {
		form.Set("private", "on")
	}
	if update.ID != "" {
		form.Set("id", update.ID)
	}
	if update.Type != "" {
		form.Set("type", update.Type)
	}
	if update.Retry > 0 {
		form.Set("retry", strconv.Itoa(update.Retry))
	}

	req, err := http.NewRequest(http.MethodPost, c.publishURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("gorcure: building publish request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("gorcure: publishing to hub: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("gorcure: hub returned %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	return strings.TrimSpace(string(body)), nil
}

// encodeData returns strings as-is and JSON-encodes everything else.
func encodeData(data any) (string, error) {
	switch v := data.(type) {
	case string:
		return v, nil
	case []byte:
		return string(v), nil
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return "", fmt.Errorf("gorcure: encoding data: %w", err)
		}
		return string(b), nil
	}
}

// looksLikeJWT reports whether s is already a signed JWT (three dot-separated parts).
func looksLikeJWT(s string) bool {
	return strings.Count(s, ".") == 2 && !strings.HasPrefix(s, "!")
}
