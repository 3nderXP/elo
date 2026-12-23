package i18n

import "testing"

func TestDetect(t *testing.T) {
	tests := map[string]struct {
		environment map[string]string
		want        Language
	}{
		"nothing set":                 {nil, English},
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
			if got := Detect(getenv); got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}
