package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/spf13/viper"
)

func TestSavePreservesServerAndUnknownSettings(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if err := os.MkdirAll(configDir(), 0700); err != nil {
		t.Fatal(err)
	}
	content := `apibase = "http://localhost:6001"
userid = "old-user"
markdown_dir = "/outside/repo/bookmarks"
host = "127.0.0.1"
port = 6001
ignore_patterns = ["archive/", "tmp*"]
ai_model = "gpt-5.4-mini"
ai_api_key_file = "/private/key"
ai_timeout_seconds = 30
ai_candidate_limit = 200
ai_result_limit = 30
[future]
enabled = true
`
	if err := os.WriteFile(Path(), []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	read := func() map[string]any {
		v := viper.New()
		v.SetConfigFile(Path())
		if err := v.ReadInConfig(); err != nil {
			t.Fatal(err)
		}
		return v.AllSettings()
	}
	before := read()
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg.APIBase = "http://127.0.0.1:6001"
	cfg.UserID = "new-user"
	if err := Save(cfg); err != nil {
		t.Fatal(err)
	}
	after := read()
	before["apibase"] = cfg.APIBase
	before["userid"] = cfg.UserID
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("settings changed unexpectedly:\nbefore=%v\nafter=%v", before, after)
	}
	info, err := os.Stat(Path())
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("config permissions changed: info=%v err=%v", info, err)
	}
	matches, err := filepath.Glob(filepath.Join(configDir(), ".config-*.toml"))
	if err != nil || len(matches) != 0 {
		t.Fatalf("temporary files left behind: %v err=%v", matches, err)
	}
}

func TestSaveCreatesConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	cfg := &Config{APIBase: "http://localhost:6001", UserID: "alex"}
	if err := Save(cfg); err != nil {
		t.Fatal(err)
	}
	got, err := Load()
	if err != nil || !reflect.DeepEqual(got, cfg) {
		t.Fatalf("got=%v err=%v", got, err)
	}
	info, err := os.Stat(Path())
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("new config must be private: info=%v err=%v", info, err)
	}
}

func TestSaveRefusesMalformedConfigWithoutOverwriting(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if err := os.MkdirAll(configDir(), 0700); err != nil {
		t.Fatal(err)
	}
	content := []byte("ai_model = [broken TOML")
	if err := os.WriteFile(Path(), content, 0600); err != nil {
		t.Fatal(err)
	}
	if err := Save(&Config{APIBase: "new"}); err == nil {
		t.Fatal("expected parse error")
	}
	after, err := os.ReadFile(Path())
	if err != nil || string(after) != string(content) {
		t.Fatal("malformed config was overwritten")
	}
}
