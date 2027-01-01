package config

import (
	"bytes"
	"log"
	"reflect"
	"strings"
	"testing"
)

func TestTheme_validate(t *testing.T) {
	var buf bytes.Buffer
	old := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(old) })

	tests := []struct {
		name    string
		theme   *Theme
		want    Theme
		wantLog string
	}{
		{
			"valid theme",
			&DefaultTheme,
			DefaultTheme,
			"",
		},
		{
			"missing colors use defaults",
			&Theme{},
			DefaultTheme,
			"",
		},
		{
			"invalid theme",
			&Theme{
				Base:   "xxx",
				Green:  "yyy",
				Yellow: "",
				Red:    "#ff0000",
				White:  "#fff",
				Grey:   "§$%a",
				Black:  "000",
			},
			Theme{
				Base:   DefaultTheme.Base,
				Green:  DefaultTheme.Green,
				Yellow: DefaultTheme.Yellow,
				Red:    "#ff0000",
				White:  "#fff",
				Grey:   DefaultTheme.Grey,
				Black:  DefaultTheme.Black,
			},
			"Invalid fields: base, green, grey, black",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf.Reset()
			tt.theme.validate()

			if !reflect.DeepEqual(*tt.theme, tt.want) {
				t.Errorf("theme.validate() = %#v, want %#v", *tt.theme, tt.want)
			}

			if tt.wantLog == "" {
				if buf.Len() != 0 {
					t.Errorf("theme.validate() logged %q, want no output", buf.String())
				}
				return
			}

			if !strings.Contains(buf.String(), tt.wantLog) {
				t.Errorf("theme.validate() logs = %q, want %q", buf.String(), tt.wantLog)
			}
		})
	}
}
