package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tjblackheart/andcli/v2/internal/config"
)

const andotpFixture = "../../internal/vaults/andotp/testdata/andotp_test.json.aes"

func TestRunPersistsConfigOnSuccess(t *testing.T) {
	app, cfgPath := setupApp(t, "andcli-test", "otp.nwo.dev")

	if err := app.run(); err != nil {
		t.Fatalf("run() error = %v", err)
	}

	assertConfigPersisted(t, cfgPath)
}

func TestRunDoesNotPersistOnOpenError(t *testing.T) {
	app, cfgPath := setupApp(t, "wrong-password", "otp.nwo.dev")

	if err := app.run(); err == nil {
		t.Fatal("run() error = nil, want an error")
	}

	if _, err := os.Stat(cfgPath); !os.IsNotExist(err) {
		t.Fatalf("config file exists after failed open: %v", err)
	}
}

func TestRunPersistsConfigOnQueryError(t *testing.T) {
	app, cfgPath := setupApp(t, "andcli-test", "definitely-no-match")

	if err := app.run(); err == nil {
		t.Fatal("run() error = nil, want an error")
	}

	assertConfigPersisted(t, cfgPath)
}

func TestConfigValidationErrorDoesNotPersist(t *testing.T) {
	home := t.TempDir()
	xdg := filepath.Join(home, "xdg")
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", xdg)

	oldArgs := os.Args
	os.Args = []string{"andcli", "-t", "andotp", filepath.Join(home, "missing.vault")}
	t.Cleanup(func() { os.Args = oldArgs })

	if _, err := config.Create(); err == nil {
		t.Fatal("config.Create() error = nil, want an error")
	}

	cfgPath := filepath.Join(xdg, "andcli", "config.yaml")
	if _, err := os.Stat(cfgPath); !os.IsNotExist(err) {
		t.Fatalf("config file exists after config validation error: %v", err)
	}
}

func assertConfigPersisted(t *testing.T, cfgPath string) {
	t.Helper()

	b, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("config file was not written: %v", err)
	}

	got := string(b)
	if !strings.Contains(got, "type: andotp") {
		t.Errorf("config missing type: %q", got)
	}
	if !strings.Contains(got, "andotp_test.json.aes") {
		t.Errorf("config missing vault file: %q", got)
	}
}

func setupApp(t *testing.T, password, query string) (*andcli, string) {
	t.Helper()

	home := t.TempDir()
	xdg := filepath.Join(home, "xdg")
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", xdg)

	fixture, err := filepath.Abs(andotpFixture)
	if err != nil {
		t.Fatal(err)
	}

	oldArgs := os.Args
	os.Args = []string{"andcli", "--passwd-stdin", "-q", query, "-t", "andotp", fixture}
	t.Cleanup(func() { os.Args = oldArgs })

	stdin, err := os.CreateTemp(t.TempDir(), "password")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := stdin.WriteString(password + "\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := stdin.Seek(0, 0); err != nil {
		t.Fatal(err)
	}

	oldStdin := os.Stdin
	os.Stdin = stdin
	t.Cleanup(func() {
		os.Stdin = oldStdin
		stdin.Close()
	})

	cfg, err := config.Create()
	if err != nil {
		t.Fatal(err)
	}

	return &andcli{cfg: cfg}, filepath.Join(xdg, "andcli", "config.yaml")
}
