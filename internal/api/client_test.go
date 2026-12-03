package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
	"time"
)

func TestSearchAIQueryEncodingAndMetadata(t *testing.T) {
	for _, query := range []string{"C++ tools", "news in Germany", "a&b=c?# +/%", "für Go & Öl"} {
		t.Run(query, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/prefix/api/ai/search" || r.URL.Query().Get("q") != query {
					t.Errorf("unexpected request: %s", r.URL)
				}
				if r.Header.Get("Accept") != "application/json" {
					t.Error("missing Accept header")
				}
				w.Header().Set("X-Markdex-Search-Mode", "keyword")
				w.Header().Set("X-Markdex-Search-Fallback", "provider_error")
				fmt.Fprint(w, `[{"hash":"1111111111111111","title":"Z first"},{"hash":"2222222222222222","title":"A second"}]`)
			}))
			defer server.Close()
			result, err := SearchAI(context.Background(), server.URL+"/prefix/", query, time.Second)
			if err != nil {
				t.Fatal(err)
			}
			if result.Mode != "keyword" || result.FallbackReason != "provider_error" {
				t.Fatalf("missing metadata: %+v", result)
			}
			if len(result.Items) != 2 || result.Items[0].Title != "Z first" || result.Items[1].Title != "A second" {
				t.Fatalf("order changed: %+v", result.Items)
			}
		})
	}
}

func TestSearchAIResponseFormats(t *testing.T) {
	for _, tt := range []struct {
		name, body string
		status     int
		wantErr    bool
		count      int
	}{
		{"empty_array", `[]`, 200, false, 0},
		{"null", `null`, 200, false, 0},
		{"legacy_items", `{"items":[{"title":"Go"}]}`, 200, false, 1},
		{"legacy_empty", `{"items":[]}`, 200, false, 0},
		{"invalid_json", `<html>bad gateway</html>`, 200, true, 0},
		{"bad_request", `invalid query`, 400, true, 0},
		{"server_error", `error`, 500, true, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				fmt.Fprint(w, tt.body)
			}))
			defer server.Close()
			result, err := SearchAI(context.Background(), server.URL, "query", time.Second)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err=%v", err)
			}
			if !tt.wantErr && (result.Items == nil || len(result.Items) != tt.count) {
				t.Fatalf("unexpected items: %+v", result.Items)
			}
		})
	}
}

func TestSearchHasIndependentTimeoutAndCancellation(t *testing.T) {
	original := httpClient
	httpClient = &http.Client{Timeout: time.Millisecond}
	t.Cleanup(func() { httpClient = original })
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(20 * time.Millisecond):
			fmt.Fprint(w, `[]`)
		case <-r.Context().Done():
		}
	}))
	defer server.Close()
	if _, err := SearchAI(context.Background(), server.URL, "query", time.Second); err != nil {
		t.Fatalf("search inherited ordinary request timeout: %v", err)
	}
	if httpClient.Timeout != time.Millisecond {
		t.Fatal("search mutated shared timeout")
	}
	_, err := SearchAI(context.Background(), server.URL, "query", time.Millisecond)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected search timeout, got %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := SearchAI(ctx, server.URL, "query", time.Second); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	if _, err := SearchAI(context.Background(), server.URL, "query", 0); err == nil {
		t.Fatal("expected invalid timeout error")
	}
}

func TestOrdinarySearchStillUsesBookmarksEndpoint(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/bookmarks" || !reflect.DeepEqual(r.URL.Query(), url.Values{"q": {"C++"}}) {
			t.Errorf("ordinary search reached wrong endpoint/query: %s", r.URL)
		}
		fmt.Fprint(w, `[]`)
	}))
	defer server.Close()
	if _, err := FetchBookmarks(server.URL, url.Values{"q": {"C++"}}); err != nil {
		t.Fatal(err)
	}
}
