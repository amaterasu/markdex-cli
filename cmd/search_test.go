package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/amaterasu/markdex-cli/internal/api"
	"github.com/spf13/cobra"
)

func TestSearchCommandPreservesRankingAndReportsMode(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	oldBase, oldJSON, oldTimeout := apiBase, searchJSON, searchTimeout
	t.Cleanup(func() { apiBase, searchJSON, searchTimeout = oldBase, oldJSON, oldTimeout })
	for _, tt := range []struct {
		name, mode, reason, wantStatus string
		json                           bool
	}{
		{"ai_json", "ai", "", "Search mode: ai", true},
		{"fallback_json", "keyword", "provider_error", `Search mode: keyword (fallback: "provider_error")`, true},
		{"fallback_text", "keyword", "not_configured", `Search mode: keyword (fallback: "not_configured")`, false},
		{"old_server", "", "", "Search mode: unknown", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/ai/search" || r.URL.Query().Get("q") != "C++ tools" {
					t.Errorf("unexpected request: %s", r.URL)
				}
				if tt.mode != "" {
					w.Header().Set("X-Markdex-Search-Mode", tt.mode)
				}
				if tt.reason != "" {
					w.Header().Set("X-Markdex-Search-Fallback", tt.reason)
				}
				// Includes a short hash to ensure text output cannot panic.
				fmt.Fprint(w, `[{"hash":"123","title":"Z most relevant"},{"hash":"2222222222222222","title":"A less relevant"}]`)
			}))
			defer server.Close()
			apiBase, searchJSON, searchTimeout = server.URL, tt.json, time.Second
			cmd := &cobra.Command{}
			cmd.SetContext(context.Background())
			var stdout, stderr bytes.Buffer
			cmd.SetOut(&stdout)
			cmd.SetErr(&stderr)
			if err := searchCmd.RunE(cmd, []string{"C++", "tools"}); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(stderr.String(), tt.wantStatus) {
				t.Fatalf("missing mode: %s", &stderr)
			}
			if tt.json {
				var items []api.Bookmark
				if err := json.Unmarshal(stdout.Bytes(), &items); err != nil {
					t.Fatalf("stdout is not clean JSON: %s err=%v", &stdout, err)
				}
				if len(items) != 2 || items[0].Title != "Z most relevant" {
					t.Fatalf("ranking changed: %+v", items)
				}
			} else if strings.Index(stdout.String(), "Z most relevant") > strings.Index(stdout.String(), "A less relevant") {
				t.Fatalf("ranking changed: %s", &stdout)
			}
		})
	}
}

func TestSearchCommandEmptyResultsAndValidation(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	oldBase, oldJSON, oldTimeout := apiBase, searchJSON, searchTimeout
	t.Cleanup(func() { apiBase, searchJSON, searchTimeout = oldBase, oldJSON, oldTimeout })
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Markdex-Search-Mode", "ai")
		fmt.Fprint(w, `[]`)
	}))
	defer server.Close()
	apiBase, searchJSON, searchTimeout = server.URL, false, time.Second
	cmd := &cobra.Command{}
	cmd.SetContext(context.Background())
	var out, status bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&status)
	if err := searchCmd.RunE(cmd, []string{"query"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "No matching entries") || !strings.Contains(status.String(), "Search mode: ai") {
		t.Fatalf("out=%s status=%s", &out, &status)
	}
	if err := searchCmd.RunE(cmd, []string{" "}); err == nil {
		t.Fatal("expected empty query error")
	}
	searchTimeout = 0
	if err := searchCmd.RunE(cmd, []string{"query"}); err == nil {
		t.Fatal("expected invalid timeout error")
	}
}
