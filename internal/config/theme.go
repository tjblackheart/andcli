package config

import (
	"log"
	"regexp"
	"strings"

	"github.com/tjblackheart/andcli/v2/internal/buildinfo"
)

type Theme struct {
	Base   string `yaml:"base"`
	Green  string `yaml:"green"`
	Yellow string `yaml:"yellow"`
	Red    string `yaml:"red"`
	Grey   string `yaml:"grey"`
	Black  string `yaml:"black"`
	White  string `yaml:"white"`
}

var DefaultTheme = Theme{
	Base:   "#39A02E",
	Green:  "#39A02E",
	Yellow: "#DB9F1F",
	Red:    "#f10000",
	Grey:   "#424242",
	Black:  "#000000",
	White:  "#FFFFFF",
}

var hexRx = regexp.MustCompile(`^#([a-fA-F0-9]{6}|[a-fA-F0-9]{3})$`)

func (t *Theme) validate() {
	invalid := []string{}

	color := func(name string, dst *string, fallback string) {
		if *dst == "" {
			*dst = fallback
			return
		}

		if !hexRx.MatchString(*dst) {
			*dst = fallback
			invalid = append(invalid, name)
		}
	}

	color("base", &t.Base, DefaultTheme.Base)
	color("green", &t.Green, DefaultTheme.Green)
	color("yellow", &t.Yellow, DefaultTheme.Yellow)
	color("red", &t.Red, DefaultTheme.Red)
	color("grey", &t.Grey, DefaultTheme.Grey)
	color("black", &t.Black, DefaultTheme.Black)
	color("white", &t.White, DefaultTheme.White)

	if len(invalid) > 0 {
		log.Printf(
			"%s: Theme errors were found and substituted by fallbacks. Invalid fields: %s\n",
			buildinfo.AppName, strings.Join(invalid, ", "),
		)
	}
}
