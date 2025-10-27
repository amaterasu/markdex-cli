package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/amaterasu/markdex-cli/internal/cache"
	"github.com/amaterasu/markdex-cli/internal/config"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var infoFlagJSON bool

var infoCmd = &cobra.Command{
	Use:   "info",
	Short: "Display system information and paths",
	Long:  "Show configuration paths, cache location, version, and other diagnostic information.",
	RunE: func(cmd *cobra.Command, args []string) error {
		if infoFlagJSON {
			return printInfoJSON()
		}
		return printInfoHuman()
	},
}

func init() {
	infoCmd.Flags().BoolVar(&infoFlagJSON, "json", false, "Output information as JSON")
}

func printInfoHuman() error {
	bold := color.New(color.Bold)
	cyan := color.New(color.FgCyan)
	green := color.New(color.FgGreen)
	yellow := color.New(color.FgYellow)

	// Version Info
	bold.Println("\n📦 Version")
	fmt.Printf("  Version:    %s\n", version)
	fmt.Printf("  Commit:     %s\n", commit)
	fmt.Printf("  Built:      %s\n", date)
	fmt.Printf("  Go:         %s\n", runtime.Version())
	fmt.Printf("  Platform:   %s/%s\n", runtime.GOOS, runtime.GOARCH)

	// Configuration
	bold.Println("\n⚙️  Configuration")
	cfgPath := config.Path()
	cyan.Printf("  Config Path: %s\n", cfgPath)

	// Check if config exists
	if _, err := os.Stat(cfgPath); err == nil {
		green.Println("  Status:      ✓ exists")
		cfg, _ := config.Load()
		if cfg.APIBase != "" {
			fmt.Printf("  API Base:    %s\n", cfg.APIBase)
		} else {
			yellow.Println("  API Base:    (not set)")
		}
		fmt.Printf("  User ID:     %s\n", cfg.UserID)
	} else {
		yellow.Println("  Status:      ⚠ not found (run 'markdex config set --api=<url>' to create)")
	}

	// Cache
	bold.Println("\n💾 Cache")
	cacheInstance := cache.New()
	cachePath := cacheInstance.Path
	cyan.Printf("  Cache Path:  %s\n", cachePath)

	if info, err := os.Stat(cachePath); err == nil {
		green.Println("  Status:      ✓ exists")
		fmt.Printf("  Size:        %d bytes\n", info.Size())
		fmt.Printf("  Modified:    %s\n", info.ModTime().Format("2006-01-02 15:04:05"))
	} else {
		yellow.Println("  Status:      ⚠ no cache (will be created on first list/search)")
	}

	// System Paths
	bold.Println("\n📁 System Paths")
	if homeDir, err := os.UserHomeDir(); err == nil {
		fmt.Printf("  Home:        %s\n", homeDir)
	}
	if cacheDir, err := os.UserCacheDir(); err == nil {
		fmt.Printf("  Cache Dir:   %s\n", filepath.Join(cacheDir, "markdex"))
	}
	if configDir, err := os.UserConfigDir(); err == nil {
		fmt.Printf("  Config Dir:  %s\n", filepath.Join(configDir, "markdex"))
	}

	fmt.Println()
	return nil
}

func printInfoJSON() error {
	cfg, _ := config.Load()
	cacheInstance := cache.New()

	info := map[string]interface{}{
		"version": map[string]string{
			"version":  version,
			"commit":   commit,
			"date":     date,
			"go":       runtime.Version(),
			"platform": fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH),
		},
		"config": map[string]interface{}{
			"path":    config.Path(),
			"apiBase": cfg.APIBase,
			"userId":  cfg.UserID,
		},
		"cache": map[string]interface{}{
			"path": cacheInstance.Path,
		},
	}

	// Add file stats if available
	if stat, err := os.Stat(config.Path()); err == nil {
		info["config"].(map[string]interface{})["exists"] = true
		info["config"].(map[string]interface{})["size"] = stat.Size()
		info["config"].(map[string]interface{})["modified"] = stat.ModTime().Unix()
	} else {
		info["config"].(map[string]interface{})["exists"] = false
	}

	if stat, err := os.Stat(cacheInstance.Path); err == nil {
		info["cache"].(map[string]interface{})["exists"] = true
		info["cache"].(map[string]interface{})["size"] = stat.Size()
		info["cache"].(map[string]interface{})["modified"] = stat.ModTime().Unix()
	} else {
		info["cache"].(map[string]interface{})["exists"] = false
	}

	// Pretty print JSON
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(info)
}
