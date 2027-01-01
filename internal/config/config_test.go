package config

import (
	"bytes"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/goccy/go-yaml"
	"github.com/tjblackheart/andcli/v2/internal/buildinfo"
	"github.com/tjblackheart/andcli/v2/internal/vaults"
)

func TestConfig_mergeExisting(t *testing.T) {
	path := filepath.Join(os.TempDir(), "andcli_test_config.yaml")

	tests := []struct {
		name  string
		have  *Config
		want  *Config
		fails bool
	}{
		{
			"merges existing",
			&Config{File: "", Type: "", ClipboardCmd: "", path: path},
			&Config{File: "/tmp/test.json", Type: "aegis", ClipboardCmd: "", path: path},
			false,
		},
		{
			"ignores nonexisting",
			&Config{File: "test.json", Type: "test", ClipboardCmd: "", path: path},
			nil,
			false,
		},
		{
			"handles default options",
			&Config{path: path},
			&Config{
				File:         "test.json",
				Type:         "test",
				ClipboardCmd: "",
				Options: &Opts{
					ShowUsernames: false,
					ShowTokens:    false,
				},
				path: path,
			},
			false,
		},
		{
			"merges session timeout",
			&Config{File: "", Type: "", ClipboardCmd: "", SessionTimeout: 0, path: path},
			&Config{File: "/tmp/test.json", Type: "aegis", ClipboardCmd: "", SessionTimeout: 600, path: path},
			false,
		},
		{
			"handles custom options",
			&Config{
				Options: &Opts{
					ShowUsernames: true,
					ShowTokens:    true,
				},
				path: path,
			},
			&Config{
				File:         "test.json",
				Type:         "test",
				ClipboardCmd: "",
				Options: &Opts{
					ShowUsernames: true,
					ShowTokens:    true,
				},
				path: path,
			},
			false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.want != nil {
				b, err := yaml.Marshal(tt.want)
				if err != nil {
					t.Fatal(err)
				}

				if err := os.WriteFile(tt.want.path, b, 0o644); err != nil {
					t.Fatal(err)
				}
			} else {
				tt.want = tt.have
			}

			err := tt.have.mergeExisting()
			if (err != nil) != tt.fails {
				t.Errorf("mergeExisting() error = %v, wantErr %v", err, tt.fails)
			}

			if !reflect.DeepEqual(tt.have, tt.want) {
				t.Errorf("mergeExisting() have = %v, want %v", tt.have, tt.want)
			}

			os.Remove(path)
		})
	}
}

func TestConfig_mergeExistingDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")

	tests := []struct {
		name  string
		raw   string
		check func(t *testing.T, cfg *Config)
	}{
		{
			"missing session timeout keeps default",
			"file: /tmp/test.json\ntype: aegis\n",
			func(t *testing.T, cfg *Config) {
				if cfg.SessionTimeout != 300 {
					t.Errorf("SessionTimeout = %d, want 300", cfg.SessionTimeout)
				}
				if !cfg.Options.ShowUsernames || cfg.Options.ShowTokens {
					t.Errorf("Options = %#v, want defaults", cfg.Options)
				}
			},
		},
		{
			"explicit zero session timeout stays disabled",
			"file: /tmp/test.json\ntype: aegis\nsession_timeout: 0\n",
			func(t *testing.T, cfg *Config) {
				if cfg.SessionTimeout != 0 {
					t.Errorf("SessionTimeout = %d, want 0", cfg.SessionTimeout)
				}
			},
		},
		{
			"partial options keep username default",
			"file: /tmp/test.json\ntype: aegis\noptions:\n  show_tokens: true\n",
			func(t *testing.T, cfg *Config) {
				if !cfg.Options.ShowUsernames || !cfg.Options.ShowTokens {
					t.Errorf("Options = %#v, want both enabled", cfg.Options)
				}
			},
		},
		{
			"explicit show_usernames false",
			"file: /tmp/test.json\ntype: aegis\noptions:\n  show_usernames: false\n",
			func(t *testing.T, cfg *Config) {
				if cfg.Options.ShowUsernames || cfg.Options.ShowTokens {
					t.Errorf("Options = %#v, want both disabled", cfg.Options)
				}
			},
		},
		{
			"partial theme uses defaults",
			"file: /tmp/test.json\ntype: aegis\ntheme:\n  base: \"#111111\"\n",
			func(t *testing.T, cfg *Config) {
				if cfg.Theme.Base != "#111111" {
					t.Errorf("Theme.Base = %q, want #111111", cfg.Theme.Base)
				}
				if cfg.Theme.Green != DefaultTheme.Green ||
					cfg.Theme.Yellow != DefaultTheme.Yellow ||
					cfg.Theme.Red != DefaultTheme.Red ||
					cfg.Theme.Grey != DefaultTheme.Grey ||
					cfg.Theme.Black != DefaultTheme.Black ||
					cfg.Theme.White != DefaultTheme.White {
					t.Errorf("Theme = %#v, want missing colors from defaults", cfg.Theme)
				}
				if DefaultTheme.Base != "#39A02E" {
					t.Errorf("DefaultTheme.Base = %q, mutated", DefaultTheme.Base)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := os.WriteFile(path, []byte(tt.raw), 0o600); err != nil {
				t.Fatal(err)
			}

			cfg := defaultConfig(path)
			old := log.Writer()
			var buf bytes.Buffer
			log.SetOutput(&buf)
			t.Cleanup(func() { log.SetOutput(old) })

			if err := cfg.mergeExisting(); err != nil {
				t.Fatal(err)
			}

			tt.check(t, cfg)
			if buf.Len() != 0 {
				t.Errorf("mergeExisting() logged %q, want no output", buf.String())
			}
		})
	}
}

func TestConfig_validate(t *testing.T) {
	path := filepath.Join(os.TempDir(), "andcli_test.json")
	defer os.Remove(path)

	os.WriteFile(path, nil, 0o644)

	tests := []struct {
		name     string
		have     *Config
		fails    bool
		contains string
	}{
		{
			"validates missing file name",
			&Config{File: "", Type: "", ClipboardCmd: ""},
			true,
			"no vault file",
		},
		{
			"validates missing file type",
			&Config{File: "test.json", Type: "", ClipboardCmd: ""},
			true,
			"no vault type",
		},
		{
			"validates clipboard binary",
			&Config{File: path, Type: "test", ClipboardCmd: "nosuchbinary"},
			true,
			"file not found",
		},
		{
			"vaildates isDir",
			&Config{File: os.TempDir(), Type: "test", ClipboardCmd: ""},
			true,
			"is a directory",
		},
		{
			"passes correct config",
			&Config{File: path, Type: "test", ClipboardCmd: ""},
			false,
			"",
		},
		{
			"passes with clipboard binary",
			&Config{File: path, Type: "test", ClipboardCmd: "ls"},
			false,
			"",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.have.validate()
			if (err != nil) != tt.fails {
				t.Errorf("Config.validate() error = %v, wantErr %v", err, tt.fails)
			}

			if !tt.fails {
				return
			}

			if !strings.Contains(err.Error(), tt.contains) {
				t.Errorf("Config.validate() have = %q, want %q", err.Error(), tt.contains)
			}
		})
	}
}

func TestConfigValidateClipboardCommandPreservesArgs(t *testing.T) {
	vault := filepath.Join(t.TempDir(), "vault.json")
	if err := os.WriteFile(vault, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	resolved, err := exec.LookPath(executable)
	if err != nil {
		t.Fatal(err)
	}

	cfg := &Config{
		File:         vault,
		Type:         "test",
		ClipboardCmd: executable + ` --name "` + executable + `"`,
	}
	if err := cfg.validate(); err != nil {
		t.Fatalf("Config.validate() error = %v", err)
	}

	want := resolved + ` --name "` + executable + `"`
	if cfg.ClipboardCmd != want {
		t.Errorf("ClipboardCmd = %q, want %q", cfg.ClipboardCmd, want)
	}
}

func TestConfig_Persist(t *testing.T) {
	fname := filepath.Join(os.TempDir(), "andcli_test_config.yaml")
	defer os.RemoveAll(fname)

	cfg := &Config{File: "test.json", Type: "aegis", ClipboardCmd: "/usr/bin/test", SessionTimeout: 300, path: fname, dirty: true}
	if err := cfg.Persist(); err != nil {
		t.Errorf("Config.Persist() error = %v, expected none", err)
		return
	}

	if _, err := os.Stat(fname); err != nil {
		if os.IsNotExist(err) {
			t.Errorf("Config.Persist() error = expected file at %q", fname)
			return
		}
		t.Errorf("Config.Persist() error = %s", err)
	}

	cfg2 := new(Config)
	b, _ := os.ReadFile(fname)
	if err := yaml.Unmarshal(b, cfg2); err != nil {
		t.Fatal(err)
	}
	cfg2.path = fname
	cfg2.dirty = true

	if !reflect.DeepEqual(cfg, cfg2) {
		t.Errorf("Config.Persist() cfg2 = %v, want %v", cfg2, cfg)
	}
}

func TestConfig_Persist_preservesComments(t *testing.T) {
	fname := filepath.Join(os.TempDir(), "andcli_test_config_comments.yaml")
	defer os.RemoveAll(fname)

	original := `# This is a comment at the top
file: /path/to/vault.json # inline comment
type: aegis
session_timeout: 300
# Comment before options
options:
  show_usernames: true # another inline
  show_tokens: false
clipboard_cmd: ""
# Comment before theme
theme:
  base: "#39A02E"
  green: "#39A02E"
  yellow: "#DB9F1F"
  red: "#f10000"
  grey: "#424242"
  black: "#000000"
  white: "#FFFFFF"
`

	if err := os.WriteFile(fname, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg := &Config{
		File:           "/new/vault.json",
		Type:           vaults.VaultType("2fas"),
		ClipboardCmd:   "pbcopy",
		SessionTimeout: 300,
		Options: &Opts{
			ShowUsernames: true,
			ShowTokens:    true,
		},
		Theme: &Theme{
			Base:   "#111111",
			Green:  "#222222",
			Yellow: "#333333",
			Red:    "#444444",
			Grey:   "#555555",
			Black:  "#666666",
			White:  "#777777",
		},
		path:  fname,
		dirty: true,
	}

	if err := cfg.Persist(); err != nil {
		t.Fatalf("Config.Persist() error = %v", err)
	}

	b, err := os.ReadFile(fname)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(b), "# This is a comment at the top") {
		t.Error("top comment was not preserved")
	}
	if !strings.Contains(string(b), "# inline comment") {
		t.Error("inline comment was not preserved")
	}
	if !strings.Contains(string(b), "# Comment before options") {
		t.Error("comment before options was not preserved")
	}
	if !strings.Contains(string(b), "# Comment before theme") {
		t.Error("comment before theme was not preserved")
	}

	if strings.Contains(string(b), "/path/to/vault.json") {
		t.Error("file path was not updated")
	}
	if strings.Contains(string(b), "aegis") {
		t.Error("type was not updated")
	}
	if !strings.Contains(string(b), "session_timeout: 300") {
		t.Error("session timeout was not persisted")
	}
}

func Test_create(t *testing.T) {
	path := filepath.Join("testdata", "empty.json")
	os.Args = []string{"andcli", path}
	abs, _ := filepath.Abs(path)

	cfgDir := os.TempDir()
	*vtype = "aegis"

	cfg, err := create(cfgDir)
	if err != nil {
		t.Fatal(err)
	}

	// default config
	want := &Config{
		File:           abs,
		Type:           vaults.VaultType(*vtype),
		SessionTimeout: 300,
		ClipboardCmd:   "",
		Options: &Opts{
			ShowUsernames: true,
			ShowTokens:    false,
		},
		Theme:   &DefaultTheme,
		path:    filepath.Join(cfgDir, buildinfo.AppName, cfgFileName),
		dirty:   true,
		timeout: 5,
	}

	if !reflect.DeepEqual(cfg, want) {
		t.Errorf("want: %#v, have: %#v", want, cfg)
	}
}

func Test_resolve(t *testing.T) {
	writeCfg := func(dir string) {
		t.Helper()
		path := filepath.Join(dir, buildinfo.AppName, cfgFileName)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name   string
		xdg    string
		hasCfg bool
	}{
		{"xdg unset uses default dir", "", false},
		{"xdg unset keeps default dir with existing config", "", true},
		{"prefers xdg when no config exists", "/tmp/xdg-test", false},
		{"keeps existing config over xdg", "/tmp/xdg-test", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("XDG_CONFIG_HOME", tt.xdg)

			dir := t.TempDir()
			if tt.hasCfg {
				writeCfg(dir)
			}

			want := dir
			if !tt.hasCfg && tt.xdg != "" {
				want = tt.xdg
			}

			if got := resolve(dir); got != want {
				t.Errorf("resolve() = %q, want %q", got, want)
			}
		})
	}
}

func TestConfig_Flags(t *testing.T) {
	args := os.Args
	defer func() { os.Args = args }()

	tmpFile, err := os.CreateTemp("", "dummy.vault")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	absPath, _ := filepath.Abs(tmpFile.Name())

	tests := []struct {
		name  string
		args  []string
		check func(*Config)
	}{
		{
			"trims query",
			[]string{"andcli", "-q", "  myquery \n", "-t", "aegis", tmpFile.Name()},
			func(c *Config) {
				if c.Query() != "myquery" {
					t.Errorf("Query() = %q, want %q", c.Query(), "myquery")
				}
			},
		},
		{
			"sanitizes utf8",
			[]string{"andcli", "-q", " \xab  myquery \xff", "-t", "2fas", tmpFile.Name()},
			func(c *Config) {
				if c.Query() != "myquery" {
					t.Errorf("Query() = %q, want %q", c.Query(), "myquery")
				}
			},
		},
		{
			"reads query from -q",
			[]string{"andcli", "-q", "query", "-t", "aegis", tmpFile.Name()},
			func(c *Config) {
				if c.Query() != "query" {
					t.Errorf("Query() = %q, want %q", c.Query(), "query")
				}
			},
		},
		{
			"reads query from --query",
			[]string{"andcli", "--query", "query", "-t", "aegis", tmpFile.Name()},
			func(c *Config) {
				if c.Query() != "query" {
					t.Errorf("Query() = %q, want %q", c.Query(), "query")
				}
			},
		},
		{
			"reads --passwd-stdin",
			[]string{"andcli", "--passwd-stdin", "-t", "aegis", tmpFile.Name()},
			func(c *Config) {
				if !c.PasswdStdin() {
					t.Error("PasswdStdin() = false, want true")
				}
			},
		},
		{
			"sets type",
			[]string{"andcli", "-t", "2fas", tmpFile.Name()},
			func(c *Config) {
				if c.Type != "2fas" {
					t.Errorf("Type = %q, want %q", c.Type, "2fas")
				}
			},
		},
		{
			"sets clipboardCmd",
			[]string{"andcli", "-c", "pbcopy", "-t", "aegis", tmpFile.Name()},
			func(c *Config) {
				if c.ClipboardCmd != "pbcopy" {
					t.Errorf("ClipboardCmd = %q, want %q", c.ClipboardCmd, "pbcopy")
				}
			},
		},
		{
			"sets file from arg[0]",
			[]string{"andcli", "-t", "aegis", tmpFile.Name()},
			func(c *Config) {
				if c.File != absPath {
					t.Errorf("File = %q, want %q", c.File, absPath)
				}
			},
		},
		{
			"sets session timeout",
			[]string{"andcli", "--session-timeout", "600", "-t", "aegis", tmpFile.Name()},
			func(c *Config) {
				if c.SessionTimeout != 600 {
					t.Errorf("SessionTimeout = %d, want %d", c.SessionTimeout, 600)
				}
			},
		},
		{
			"session timeout disabled on 0",
			[]string{"andcli", "--session-timeout", "0", "-t", "aegis", tmpFile.Name()},
			func(c *Config) {
				if c.SessionTimeout != 0 {
					t.Errorf("SessionTimeout = %d, want %d", c.SessionTimeout, 0)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			os.Args = tt.args
			cfg := &Config{
				Options: &Opts{},
				Theme:   &DefaultTheme,
			}
			if err := cfg.parseFlags(); err != nil {
				t.Fatalf("parseFlags() failed: %v", err)
			}
			tt.check(cfg)
		})
	}
}
