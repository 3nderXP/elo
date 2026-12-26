package cli

import (
	"context"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/gift"
	"github.com/3nderXP/elo/internal/i18n"
)

// oneGift is a shelf with a single gift.
type oneGift struct {
	name    string
	wrapped []byte
}

func (g oneGift) Take(_ context.Context, name string) ([]byte, error) {
	if name != g.name {
		return nil, gift.UnknownCodeError{}
	}
	return g.wrapped, nil
}

func TestCodeUnlocksATheme(t *testing.T) {
	s := newSession(t)
	code := gift.DrawCode()
	name, wrapped, err := gift.Wrap(code, []byte("format = 1\nkind = \"theme\""))
	if err != nil {
		t.Fatal(err)
	}
	s.gifts = oneGift{name: name, wrapped: wrapped}
	if got := s.mustRun(t, append([]string{"unlock"}, strings.Split(strings.ToLower(code.String()), "-")...)...); !strings.Contains(got, "The theme Desert is yours.") {
		t.Errorf("got %q", got)
	}
	if got := s.run("unlock", "0000-0000-0000"); got.code != exitFailure || !strings.Contains(got.stderr, "Nothing opens with this code") {
		t.Errorf("got %+v", got)
	}
	s.language = i18n.BrazilianPortuguese
	if got := s.run("unlock", "hello"); got.code != exitFailure || !strings.Contains(got.stderr, "Isto não é um código") {
		t.Errorf("got %+v", got)
	}
	if got := s.run("unlock"); got.code != exitFailure || !strings.Contains(got.stderr, "<code>") {
		t.Errorf("got %+v", got)
	}
}
