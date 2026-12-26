package gift

import (
	"crypto/rand"
	"strings"
)

const (
	// alphabet has no letter that looks like a number.
	alphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

	codeLength  = 12
	groupLength = 4
	separator   = "-"
)

// lookalikes corrects what people type instead of the numbers.
var lookalikes = strings.NewReplacer(" ", "", separator, "", "O", "0", "I", "1", "L", "1")

// Code opens one gift. It is the only key of it, so it is always drawn and never chosen.
type Code string

func DrawCode() Code {
	drawn := make([]byte, codeLength)
	// It never returns an error: the program stops when the system has no randomness.
	_, _ = rand.Read(drawn)
	for i, number := range drawn {
		drawn[i] = alphabet[int(number)%len(alphabet)]
	}
	return Code(drawn)
}

// ParseCode ignores letter case, spaces, and hyphens.
func ParseCode(text string) (Code, error) {
	code := lookalikes.Replace(strings.ToUpper(strings.TrimSpace(text)))
	if len(code) != codeLength || strings.Trim(code, alphabet) != "" {
		return "", InvalidCodeError{}
	}
	return Code(code), nil
}

func (c Code) String() string {
	var groups []string
	for start := 0; start < len(c); start += groupLength {
		groups = append(groups, string(c[start:min(start+groupLength, len(c))]))
	}
	return strings.Join(groups, separator)
}
