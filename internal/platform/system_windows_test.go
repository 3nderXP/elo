package platform

import (
	"regexp"
	"testing"
)

func TestSystemLanguageHasACode(t *testing.T) {
	if got := SystemLanguage(); !regexp.MustCompile("^[a-z]{2,3}(-|$)").MatchString(got) {
		t.Errorf("got %q", got)
	}
}
