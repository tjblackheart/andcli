package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/tjblackheart/andcli/v2/internal/config"
	"github.com/tjblackheart/andcli/v2/internal/input"
	"github.com/tjblackheart/andcli/v2/internal/model"
	"github.com/tjblackheart/andcli/v2/internal/spinner"
	"github.com/tjblackheart/andcli/v2/internal/vaults"

	_ "github.com/tjblackheart/andcli/v2/internal/vaults/aegis"
	_ "github.com/tjblackheart/andcli/v2/internal/vaults/andotp"
	_ "github.com/tjblackheart/andcli/v2/internal/vaults/ente"
	_ "github.com/tjblackheart/andcli/v2/internal/vaults/keepass"
	_ "github.com/tjblackheart/andcli/v2/internal/vaults/protonauth"
	_ "github.com/tjblackheart/andcli/v2/internal/vaults/protonpass"
	_ "github.com/tjblackheart/andcli/v2/internal/vaults/stratum"
	_ "github.com/tjblackheart/andcli/v2/internal/vaults/twofas"
)

type andcli struct{ cfg *config.Config }

func main() {
	log.SetFlags(0)

	cfg, err := config.Create()
	if err != nil {
		log.Fatalln(err)
	}

	ac := &andcli{cfg: cfg}
	if err := ac.run(); err != nil {
		log.Fatalln(err)
	}
}

func (ac *andcli) run() error {
	vault, err := ac.open()
	if err != nil {
		return fmt.Errorf("error reading file: %w", err)
	}

	if err := ac.cfg.Persist(); err != nil {
		return fmt.Errorf("save config: %w", err)
	}

	entries := vault.Entries()

	if ac.cfg.Query() != "" {
		entry, err := vaults.Find(ac.cfg.Query(), entries)
		if err != nil {
			return err
		}

		token, exp := entry.GenerateTOTP()
		until := max(exp-time.Now().Unix(), 0)

		fmt.Printf("%s %s %ds\n", entry.Issuer, token, until)

		return nil
	}

	m := model.New(entries, ac.cfg)
	_, err = tea.NewProgram(m).Run()

	return err
}

func (ac *andcli) open() (vaults.Vault, error) {
	name := ac.cfg.File
	if _, ok := os.LookupEnv("ANDCLI_HIDE_ABSPATH"); ok {
		name = filepath.Base(ac.cfg.File)
	}
	log.Printf("Opening %s ...", name)

	pw, err := ac.password()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), ac.cfg.DecryptionTimeoutD())
	defer cancel()

	s := spinner.Brew.SetSuffix("Decrypting ...")
	s.Start()
	defer s.Stop()

	return vaults.Open(ctx, ac.cfg.File, pw, ac.cfg.Type)
}

func (ac *andcli) password() ([]byte, error) {
	if !ac.cfg.PasswdStdin() {
		return input.Hidden("Password: ")
	}

	log.Printf("Reading password from stdin ...")
	return input.Stdin()
}
