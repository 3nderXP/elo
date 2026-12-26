package gift

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/pbkdf2"
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

// Changing any of these makes every code that already exists stop working.
const (
	salt        = "elo gift 1"
	namePurpose = "name"
	keyPurpose  = "key"
	// rounds make each guess slow, because anybody can download a gift and try codes on it.
	rounds   = 600_000
	keySize  = 32
	nameSize = 16
)

// wrapping is what a code becomes. The name is public, and does not help to find the key.
type wrapping struct {
	name string
	seal cipher.AEAD
}

func (c Code) wrapping() (wrapping, error) {
	secret, err := pbkdf2.Key(sha256.New, string(c), []byte(salt), rounds, keySize)
	if err != nil {
		return wrapping{}, err
	}
	name, nameErr := hkdf.Expand(sha256.New, secret, namePurpose, nameSize)
	key, keyErr := hkdf.Expand(sha256.New, secret, keyPurpose, keySize)
	if err := errors.Join(nameErr, keyErr); err != nil {
		return wrapping{}, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return wrapping{}, err
	}
	seal, err := cipher.NewGCMWithRandomNonce(block)
	return wrapping{name: hex.EncodeToString(name), seal: seal}, err
}

// Wrap returns the public name of a gift and its content, which only the code opens.
func Wrap(code Code, content []byte) (name string, wrapped []byte, err error) {
	paper, err := code.wrapping()
	if err != nil {
		return "", nil, err
	}
	return paper.name, paper.seal.Seal(nil, nil, content, nil), nil
}

func (w wrapping) open(wrapped []byte) ([]byte, error) {
	content, err := w.seal.Open(nil, nil, wrapped, nil)
	if err != nil {
		return nil, DamagedError{Cause: err}
	}
	return content, nil
}
