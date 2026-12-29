// Package ciromaciel is a client for the free API of https://ciromaciel.click:
// web pages as Markdown, charts, speech, favicons, time zones and the books of
// the site. No key is needed. The contract is https://ciromaciel.click/openapi.json
package ciromaciel

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	defaultHost = "https://api.ciromaciel.click"
	jwtBearer   = "urn:ietf:params:oauth:grant-type:jwt-bearer"
)

// Error is a refused call. Resolution says what to do next.
type Error struct {
	Status     int
	Code       string
	Detail     string
	Resolution string
}

func (e *Error) Error() string {
	return strings.TrimSpace(fmt.Sprintf("%d %s: %s %s", e.Status, e.Code, e.Detail, e.Resolution))
}

// Client calls the API. Create one with New; it is safe for concurrent use.
type Client struct {
	HTTP      *http.Client
	Host      string
	isKeyed   bool
	isSandbox bool

	mutex     sync.Mutex
	assertion string
	token     string
	expiresAt time.Time
}

// Option changes how a Client works.
type Option func(*Client)

// WithKey makes the client get a free key by itself, which raises the limit from 60 to 300 requests a minute.
func WithKey() Option { return func(c *Client) { c.isKeyed = true } }

// WithSandbox makes every call return a fixed example. Nothing runs.
func WithSandbox() Option { return func(c *Client) { c.isSandbox = true } }

// New returns a client that works without a key.
func New(options ...Option) *Client {
	client := &Client{HTTP: &http.Client{Timeout: 90 * time.Second}, Host: defaultHost}
	for _, option := range options {
		option(client)
	}
	return client
}

func (c *Client) send(ctx context.Context, method, address, contentType, authorization string, body io.Reader, out any) error {
	request, err := http.NewRequestWithContext(ctx, method, address, body)
	if err != nil {
		return err
	}
	request.Header.Set("Accept", "application/json")
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	if authorization != "" {
		request.Header.Set("Authorization", authorization)
	}
	response, err := c.HTTP.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}
	if response.StatusCode >= 400 {
		var problem struct {
			Code, Detail, Resolution string
			OAuthError               string `json:"error"`
			OAuthDetail              string `json:"error_description"`
		}
		// A body that is not JSON still leaves the status, which is what matters here
		_ = json.Unmarshal(data, &problem)
		return &Error{Status: response.StatusCode, Code: problem.Code + problem.OAuthError, Detail: problem.Detail + problem.OAuthDetail, Resolution: problem.Resolution}
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(data, out)
}

// accessToken registers once per client and exchanges the assertion again a minute before the token expires.
func (c *Client) accessToken(ctx context.Context) (string, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.token != "" && time.Now().Before(c.expiresAt) {
		return c.token, nil
	}
	if c.assertion == "" {
		var registration struct {
			Assertion string `json:"identity_assertion"`
		}
		if err := c.send(ctx, http.MethodPost, c.Host+"/agent/identity", "application/json", "", strings.NewReader(`{"type":"anonymous"}`), &registration); err != nil {
			return "", err
		}
		c.assertion = registration.Assertion
	}
	form := url.Values{"grant_type": {jwtBearer}, "assertion": {c.assertion}}
	var answer struct {
		Token   string `json:"access_token"`
		Seconds int    `json:"expires_in"`
	}
	if err := c.send(ctx, http.MethodPost, c.Host+"/oauth2/token", "application/x-www-form-urlencoded", "", strings.NewReader(form.Encode()), &answer); err != nil {
		return "", err
	}
	c.token = answer.Token
	c.expiresAt = time.Now().Add(time.Duration(answer.Seconds-60) * time.Second)
	return c.token, nil
}

// Call runs any operation of the API. body may be nil, and out may be a pointer to a struct or to a map.
func (c *Client) Call(ctx context.Context, method, path string, body, out any) error {
	base := c.Host
	if c.isSandbox {
		base += "/sandbox"
	}
	authorization := ""
	if c.isKeyed {
		token, err := c.accessToken(ctx)
		if err != nil {
			return err
		}
		authorization = "Bearer " + token
	}
	if body == nil {
		return c.send(ctx, method, base+path, "", authorization, nil, out)
	}
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}
	return c.send(ctx, method, base+path, "application/json", authorization, bytes.NewReader(data), out)
}

func (c *Client) post(ctx context.Context, path string, body, out any) error {
	return c.Call(ctx, http.MethodPost, path, body, out)
}

func (c *Client) get(ctx context.Context, path string, query url.Values, out any) error {
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	return c.Call(ctx, http.MethodGet, path, nil, out)
}

// CreatePassword generates a random password.
func (c *Client) CreatePassword(ctx context.Context, body, out any) error {
	return c.post(ctx, "/v1/passwords", body, out)
}

// CompareTimezones shows one moment in several zones.
func (c *Client) CompareTimezones(ctx context.Context, body, out any) error {
	return c.post(ctx, "/v1/timezone-comparisons", body, out)
}

// CreateChart draws a chart from CSV.
func (c *Client) CreateChart(ctx context.Context, body, out any) error {
	return c.post(ctx, "/v1/charts", body, out)
}

// CreateFavicon generates a favicon set.
func (c *Client) CreateFavicon(ctx context.Context, body, out any) error {
	return c.post(ctx, "/v1/favicons", body, out)
}

// CreateBackground generates a background image.
func (c *Client) CreateBackground(ctx context.Context, body, out any) error {
	return c.post(ctx, "/v1/backgrounds", body, out)
}

// CreateMindmap creates a mind map from an outline.
func (c *Client) CreateMindmap(ctx context.Context, body, out any) error {
	return c.post(ctx, "/v1/mindmaps", body, out)
}

// ConvertPageToMarkdown reads a public web page as Markdown.
func (c *Client) ConvertPageToMarkdown(ctx context.Context, body, out any) error {
	return c.post(ctx, "/v1/markdown", body, out)
}

// CreateSpeech starts a job that reads a text aloud. Follow it with WaitForJob.
func (c *Client) CreateSpeech(ctx context.Context, body, out any) error {
	return c.post(ctx, "/v1/speeches", body, out)
}

// RunBatch runs several operations in one call.
func (c *Client) RunBatch(ctx context.Context, body, out any) error {
	return c.post(ctx, "/v1/batch", body, out)
}

// GetJob reads a job.
func (c *Client) GetJob(ctx context.Context, id string, out any) error {
	return c.get(ctx, "/v1/jobs/"+url.PathEscape(id), nil, out)
}

// ListTools lists the tools of the site.
func (c *Client) ListTools(ctx context.Context, query url.Values, out any) error {
	return c.get(ctx, "/v1/tools", query, out)
}

// ListBooks lists the books, with price and store.
func (c *Client) ListBooks(ctx context.Context, query url.Values, out any) error {
	return c.get(ctx, "/v1/books", query, out)
}

// GetBook reads one book.
func (c *Client) GetBook(ctx context.Context, slug string, out any) error {
	return c.get(ctx, "/v1/books/"+url.PathEscape(slug), nil, out)
}

// SearchSite finds pages of ciromaciel.click.
func (c *Client) SearchSite(ctx context.Context, words string, out any) error {
	return c.get(ctx, "/v1/search", url.Values{"q": {words}}, out)
}

// GetUsage reads the use of the key. It needs WithKey.
func (c *Client) GetUsage(ctx context.Context, out any) error {
	return c.get(ctx, "/v1/usage", nil, out)
}

// WaitForJob reads a job every two seconds until it ends or ctx does. A failed job is returned with its status.
func (c *Client) WaitForJob(ctx context.Context, id string) (map[string]any, error) {
	for {
		var job map[string]any
		if err := c.GetJob(ctx, id, &job); err != nil {
			return nil, err
		}
		if job["status"] == "succeeded" || job["status"] == "failed" {
			return job, nil
		}
		select {
		case <-ctx.Done():
			return job, ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
}
