package gopkg

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// DefaultBaseURL is the default host queried by [Client].
const DefaultBaseURL = "https://pkg.go.dev"

// ErrEmptyQuery is returned when a search query is blank or only whitespace.
var ErrEmptyQuery = errors.New("query must not be empty")

// Client searches the pkg.go.dev index.
//
// Zero values are usable: a nil HTTP client falls back to [http.DefaultClient],
// and an empty BaseURL falls back to [DefaultBaseURL].
type Client struct {
	HTTPClient *http.Client
	BaseURL    string
}

// NewClient returns a Client configured for pkg.go.dev.
func NewClient() *Client {
	return &Client{
		HTTPClient: http.DefaultClient,
		BaseURL:    DefaultBaseURL,
	}
}

// Search queries pkg.go.dev using a default client and returns matching import paths.
func Search(ctx context.Context, query string) ([]string, error) {
	return NewClient().Search(ctx, query)
}

// Search queries the configured pkg.go.dev-compatible endpoint and returns matching
// import paths in the same order they appear in the search results page.
func (c *Client) Search(ctx context.Context, query string) ([]string, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, ErrEmptyQuery
	}

	if c == nil {
		c = NewClient()
	}

	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	baseURL := strings.TrimRight(c.BaseURL, "/")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}

	requestURL := fmt.Sprintf("%s/search?q=%s", baseURL, url.QueryEscape(query))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build search request: %w", err)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request search results: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("search request failed: unexpected status %s", resp.Status)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("parse search results: %w", err)
	}

	results := make([]string, 0)
	seen := make(map[string]struct{})
	doc.Find(".SearchSnippet-headerContainer a").Each(func(_ int, s *goquery.Selection) {
		href, ok := s.Attr("href")
		if !ok {
			return
		}

		candidate := strings.TrimLeft(href, "/")
		if candidate == "" {
			return
		}
		if _, ok := seen[candidate]; ok {
			return
		}

		seen[candidate] = struct{}{}
		results = append(results, candidate)
	})

	return results, nil
}

// FormatResults joins import paths into newline-delimited output.
// When limit is greater than zero, only the first limit entries are included.
func FormatResults(results []string, limit int) string {
	if limit > 0 && limit < len(results) {
		results = results[:limit]
	}

	return strings.Join(results, "\n")
}
