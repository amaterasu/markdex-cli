package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Bookmark struct {
	Title       string   `json:"title"`
	URL         string   `json:"url"`
	Description string   `json:"description,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Section     string   `json:"section,omitempty"`
	Hash        string   `json:"hash,omitempty"`
	SourceFile  string   `json:"source_file,omitempty"`
	Line        int      `json:"line,omitempty"`
	Usage       int      `json:"usage,omitempty"`
}

type Usage struct {
	Hash       string `json:"hash"`
	UserId     string `json:"user_id"`
	Usage      int    `json:"usage"`
	TotalUsage int    `json:"total_usage"`
}

type apiResponse struct {
	Items []Bookmark `json:"items"`
	Total int        `json:"total"`
}

type UsageRequest struct {
	Hash   string `json:"hash"`
	UserId string `json:"user_id"`
}

var httpClient = &http.Client{Timeout: 12 * time.Second}

// CreateBookmarkRequest represents the POST body for creating a bookmark.
type CreateBookmarkRequest struct {
	URL         string   `json:"url"`
	AI          bool     `json:"ai"`
	Title       string   `json:"title,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Description string   `json:"description,omitempty"`
	SourceFile  string   `json:"source_file,omitempty"`
}

// CreateBookmark creates a bookmark (AI-assisted if AI=true) and returns the created bookmark.
func CreateBookmark(base string, req CreateBookmarkRequest) (Bookmark, error) {
	endpoint := base + "/api/bookmarks"
	body, err := json.Marshal(req)
	if err != nil {
		return Bookmark{}, err
	}
	httpReq, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(body))
	if err != nil {
		return Bookmark{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	resp, err := httpClient.Do(httpReq)
	if err != nil {
		return Bookmark{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return Bookmark{}, fmt.Errorf("http %d", resp.StatusCode)
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return Bookmark{}, err
	}
	var bk Bookmark
	if err := json.Unmarshal(b, &bk); err != nil {
		return Bookmark{}, fmt.Errorf("failed to decode response: %w", err)
	}
	return bk, nil
}

func UseBookmark(base string, q url.Values) (Usage, error) {

	endpoint := base + "/api/usage"

	reqBody := UsageRequest{
		Hash:   q.Get("hash"),
		UserId: q.Get("user_id"),
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return Usage{}, err
	}

	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonBody))
	if err != nil {
		return Usage{}, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return Usage{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return Usage{}, fmt.Errorf("http %d", resp.StatusCode)
	}

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return Usage{}, err
	}

	var usage Usage
	if err := json.Unmarshal(b, &usage); err != nil {
		return Usage{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return usage, nil
}

func FetchBookmarks(base string, q url.Values) ([]Bookmark, error) {
	endpoint := base + "/api/bookmarks"
	if qs := q.Encode(); qs != "" {
		endpoint += "?" + qs
	}
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("http %d", resp.StatusCode)
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	// attempt decode flexible formats (either a raw array or an object with items field)
	var arr []Bookmark
	if err := json.Unmarshal(b, &arr); err == nil {
		// Successfully decoded slice (could be empty)
		if arr == nil { // normalize nil slice to empty
			arr = []Bookmark{}
		}
		return arr, nil
	}
	var ar apiResponse
	if err := json.Unmarshal(b, &ar); err == nil {
		if ar.Items == nil {
			return []Bookmark{}, nil
		}
		return ar.Items, nil
	}
	return nil, errors.New("unexpected response format")
}

// SearchResult retains server ranking and reports whether AI or keyword search ran.
type SearchResult struct {
	Items          []Bookmark
	Mode           string
	FallbackReason string
}

// SearchAI uses a separate timeout from ordinary requests because the server may
// wait for OpenAI before falling back. The context also cancels the HTTP request.
func SearchAI(ctx context.Context, base, query string, timeout time.Duration) (SearchResult, error) {
	if timeout <= 0 {
		return SearchResult{}, errors.New("search timeout must be greater than zero")
	}
	endpoint, err := url.Parse(strings.TrimRight(base, "/") + "/api/ai/search")
	if err != nil {
		return SearchResult{}, err
	}
	values := endpoint.Query()
	values.Set("q", query)
	endpoint.RawQuery = values.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return SearchResult{}, err
	}
	req.Header.Set("Accept", "application/json")
	client := *httpClient
	client.Timeout = timeout
	resp, err := client.Do(req)
	if err != nil {
		return SearchResult{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return SearchResult{}, fmt.Errorf("http %d", resp.StatusCode)
	}
	result := SearchResult{
		Mode:           resp.Header.Get("X-Markdex-Search-Mode"),
		FallbackReason: resp.Header.Get("X-Markdex-Search-Fallback"),
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return SearchResult{}, err
	}
	var arr []Bookmark
	if err := json.Unmarshal(b, &arr); err == nil {
		if arr == nil {
			arr = []Bookmark{}
		}
		result.Items = arr
		return result, nil
	}
	var ar apiResponse
	if err := json.Unmarshal(b, &ar); err == nil {
		if ar.Items == nil {
			ar.Items = []Bookmark{}
		}
		result.Items = ar.Items
		return result, nil
	}
	return SearchResult{}, errors.New("unexpected response format")
}
