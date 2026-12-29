package main

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strings"
)

// The character sets a password can draw from.
const (
	lowercaseChars = "abcdefghijklmnopqrstuvwxyz"
	uppercaseChars = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digitChars     = "0123456789"
	symbolChars    = "!@#$%^&*()-_=+[]{};:,.?/"

	// safeSymbolChars are the symbols that need no quoting in a POSIX shell.
	safeSymbolChars = "-_.+=@"

	// lookalikeChars are the characters users confuse in small type.
	lookalikeChars = "Il1O0o"

	minLength = 4
	maxLength = 128
)

// PasswordOptions describes the password a user asked for.
type PasswordOptions struct {
	Length       int  `json:"length"`
	Lowercase    bool `json:"lowercase"`
	Uppercase    bool `json:"uppercase"`
	Digits       bool `json:"digits"`
	Symbols      bool `json:"symbols"`
	SafeSymbols  bool `json:"safeSymbols"`
	NoLookalikes bool `json:"noLookalikes"`
	RequireEach  bool `json:"requireEach"`
}

// Password is a generated password, with how much choice it came from.
type Password struct {
	Value    string  `json:"value"`
	Entropy  float64 `json:"entropy"`
	PoolSize int     `json:"poolSize"`
}

// characterSets returns the selected sets, in a fixed order, without the
// look-alike characters when the user asked for that.
func (o PasswordOptions) characterSets() []string {
	symbols := symbolChars
	if o.SafeSymbols {
		symbols = safeSymbolChars
	}
	sets := make([]string, 0, 4)
	for _, selected := range []struct {
		on    bool
		chars string
	}{
		{o.Lowercase, lowercaseChars},
		{o.Uppercase, uppercaseChars},
		{o.Digits, digitChars},
		{o.Symbols, symbols},
	} {
		if !selected.on {
			continue
		}
		chars := selected.chars
		if o.NoLookalikes {
			chars = removeChars(chars, lookalikeChars)
		}
		if chars != "" {
			sets = append(sets, chars)
		}
	}
	return sets
}

// generatePassword builds a password with crypto/rand, which is the only
// source of randomness fit for one. Every character is picked uniformly,
// and with RequireEach the result holds at least one of each selected set.
func generatePassword(opts PasswordOptions) (Password, error) {
	if opts.Length < minLength || opts.Length > maxLength {
		return Password{}, fmt.Errorf("length must be between %d and %d characters", minLength, maxLength)
	}

	sets := opts.characterSets()
	if len(sets) == 0 {
		return Password{}, errors.New("select at least one character type")
	}
	if opts.RequireEach && opts.Length < len(sets) {
		return Password{}, fmt.Errorf("length must be at least %d to include one of each selected type", len(sets))
	}

	pool := strings.Join(sets, "")
	chars := make([]byte, 0, opts.Length)

	if opts.RequireEach {
		for _, set := range sets {
			ch, err := randomChar(set)
			if err != nil {
				return Password{}, err
			}
			chars = append(chars, ch)
		}
	}
	for len(chars) < opts.Length {
		ch, err := randomChar(pool)
		if err != nil {
			return Password{}, err
		}
		chars = append(chars, ch)
	}
	if err := shuffle(chars); err != nil {
		return Password{}, err
	}

	entropy := float64(opts.Length) * math.Log2(float64(len(pool)))
	return Password{
		Value:    string(chars),
		Entropy:  math.Round(entropy*10) / 10,
		PoolSize: len(pool),
	}, nil
}

// randomChar returns a uniformly random character of set.
func randomChar(set string) (byte, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(len(set))))
	if err != nil {
		return 0, fmt.Errorf("read randomness: %w", err)
	}
	return set[n.Int64()], nil
}

// shuffle randomizes chars in place with Fisher-Yates, so that the
// characters placed first for RequireEach do not stay at the front.
func shuffle(chars []byte) error {
	for i := len(chars) - 1; i > 0; i-- {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			return fmt.Errorf("read randomness: %w", err)
		}
		j := int(n.Int64())
		chars[i], chars[j] = chars[j], chars[i]
	}
	return nil
}

// removeChars returns s without any character of drop.
func removeChars(s, drop string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if !strings.ContainsRune(drop, r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}
