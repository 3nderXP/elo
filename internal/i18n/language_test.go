package i18n

import "testing"

func TestDetect(t *testing.T) {
	tests := map[string]struct {
		environment map[string]string
		want        Language
	}{
		"system in Portuguese":        {map[string]string{"LANG": "pt_BR.UTF-8"}, BrazilianPortuguese},
		"system in English":           {map[string]string{"LANG": "en_US.UTF-8"}, English},
		"unsupported language":        {map[string]string{"LANG": "fr_FR.UTF-8"}, English},
		"C locale":                    {map[string]string{"LC_ALL": "C", "LANG": "pt_BR.UTF-8"}, English},
		"messages differ from system": {map[string]string{"LC_MESSAGES": "pt_BR", "LANG": "en_US"}, BrazilianPortuguese},
		"ELO_LANG wins":               {map[string]string{"ELO_LANG": "pt-BR", "LC_ALL": "en_US"}, BrazilianPortuguese},
		"only the language code":      {map[string]string{"ELO_LANG": "PT"}, BrazilianPortuguese},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			getenv := func(variable string) string { return test.environment[variable] }
			if got := Detect(getenv, "en-US"); got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestDetectAsksTheSystemWithoutVariables(t *testing.T) {
	nothing := func(string) string { return "" }
	for system, want := range map[string]Language{"": English, "pt-BR": BrazilianPortuguese, "fr-FR": English} {
		if got := Detect(nothing, system); got != want {
			t.Errorf("%q: got %q, want %q", system, got, want)
		}
	}
}

func TestChoose(t *testing.T) {
	system := map[string]string{"LANG": "en_US.UTF-8"}
	forced := map[string]string{"ELO_LANG": "en", "LANG": "pt_BR.UTF-8"}
	tests := map[string]struct {
		environment map[string]string
		saved       string
		want        Language
	}{
		"saved wins over the system":   {system, "pt-BR", BrazilianPortuguese},
		"nothing saved":                {system, "", English},
		"ELO_LANG wins over the saved": {forced, "pt-BR", English},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			getenv := func(variable string) string { return test.environment[variable] }
			if got := Choose(getenv, test.saved, ""); got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}
