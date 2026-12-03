package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/amaterasu/markdex-cli/internal/api"
	"github.com/amaterasu/markdex-cli/internal/config"
)

var (
	searchJSON    bool
	searchTimeout time.Duration
)

var searchCmd = &cobra.Command{
	Use:   "search <natural-language-query>",
	Short: "AI-powered natural language bookmark search (with keyword fallback)",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		q := strings.Join(args, " ")
		if strings.TrimSpace(q) == "" {
			return errors.New("empty query")
		}
		cfg, _ := config.Load()
		base := firstNonEmpty(apiBase, cfg.APIBase)
		if base == "" {
			return fmt.Errorf("API base not set (use markdex config set --api <url>)")
		}
		ctx, cancel := signal.NotifyContext(cmd.Context(), os.Interrupt)
		defer cancel()
		result, err := api.SearchAI(ctx, base, q, searchTimeout)
		if err != nil {
			return err
		}
		// Status goes to stderr, keeping --json stdout machine-readable.
		switch result.Mode {
		case "ai":
			fmt.Fprintln(cmd.ErrOrStderr(), "Search mode: ai")
		case "keyword":
			if result.FallbackReason != "" {
				fmt.Fprintf(cmd.ErrOrStderr(), "Search mode: keyword (fallback: %q)\n", result.FallbackReason)
			} else {
				fmt.Fprintln(cmd.ErrOrStderr(), "Search mode: keyword")
			}
		default:
			fmt.Fprintln(cmd.ErrOrStderr(), "Search mode: unknown (server did not report a recognized mode)")
		}
		items := result.Items
		if searchJSON {
			enc := json.NewEncoder(cmd.OutOrStdout())
			enc.SetIndent("", "  ")
			return enc.Encode(items)
		}
		if len(items) == 0 {
			fmt.Fprintln(cmd.OutOrStdout(), "No matching entries found.")
			return nil
		}
		for _, b := range items {
			hash := b.Hash
			if len(hash) > 7 {
				hash = hash[:7]
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s  %-40s  %s\n", hash, truncate(b.Title, 40), b.Tags)
		}
		return nil
	},
}

func init() {
	searchCmd.Flags().BoolVar(&searchJSON, "json", false, "Output JSON")
	searchCmd.Flags().DurationVar(&searchTimeout, "timeout", 45*time.Second, "HTTP timeout; set above the server's ai_timeout_seconds")
	rootCmd.AddCommand(searchCmd)
}
