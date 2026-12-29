package main

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

var allTypes = PasswordOptions{
	Length:    24,
	Lowercase: true,
	Uppercase: true,
	Digits:    true,
	Symbols:   true,
}

func TestGenerateUsesEverySelectedType(t *testing.T) {
	opts := allTypes
	opts.RequireEach = true

	for range 100 {
		pw, err := generatePassword(opts)
		if err != nil {
			t.Fatalf("generatePassword: %v", err)
		}
		if len(pw.Value) != opts.Length {
			t.Fatalf("len = %d, want %d", len(pw.Value), opts.Length)
		}
		for name, set := range map[string]string{
			"lowercase": lowercaseChars,
			"uppercase": uppercaseChars,
			"digits":    digitChars,
			"symbols":   symbolChars,
		} {
			if !strings.ContainsAny(pw.Value, set) {
				t.Fatalf("%q has no %s character", pw.Value, name)
			}
		}
	}
}

func TestGenerateUsesOnlySelectedCharacters(t *testing.T) {
	opts := PasswordOptions{Length: 64, Digits: true}

	pw, err := generatePassword(opts)
	if err != nil {
		t.Fatalf("generatePassword: %v", err)
	}
	for _, r := range pw.Value {
		if !strings.ContainsRune(digitChars, r) {
			t.Fatalf("%q holds %q, which is not a digit", pw.Value, r)
		}
	}
}

func TestGenerateSkipsLookalikes(t *testing.T) {
	opts := allTypes
	opts.NoLookalikes = true
	opts.Length = 128

	pw, err := generatePassword(opts)
	if err != nil {
		t.Fatalf("generatePassword: %v", err)
	}
	if strings.ContainsAny(pw.Value, lookalikeChars) {
		t.Fatalf("%q holds a look-alike character", pw.Value)
	}
	for _, set := range opts.characterSets() {
		if strings.ContainsAny(set, lookalikeChars) {
			t.Fatalf("character set %q still holds a look-alike", set)
		}
	}
}

func TestGenerateIsRandom(t *testing.T) {
	first, err := generatePassword(allTypes)
	if err != nil {
		t.Fatalf("generatePassword: %v", err)
	}
	second, err := generatePassword(allTypes)
	if err != nil {
		t.Fatalf("generatePassword: %v", err)
	}
	if first.Value == second.Value {
		t.Fatalf("two calls returned the same password %q", first.Value)
	}
}

func TestGenerateEntropy(t *testing.T) {
	pw, err := generatePassword(allTypes)
	if err != nil {
		t.Fatalf("generatePassword: %v", err)
	}
	if pw.PoolSize != len(lowercaseChars)+len(uppercaseChars)+len(digitChars)+len(symbolChars) {
		t.Fatalf("pool = %d, want every selected character", pw.PoolSize)
	}
	// 24 characters of a 92-character pool are worth about 156 bits.
	if pw.Entropy < 150 || pw.Entropy > 160 {
		t.Fatalf("entropy = %v, want about 156", pw.Entropy)
	}
}

func TestGenerateRejectsInvalidOptions(t *testing.T) {
	tests := map[string]PasswordOptions{
		"no character type":      {Length: 16},
		"too short":              {Length: minLength - 1, Lowercase: true},
		"too long":               {Length: maxLength + 1, Lowercase: true},
		"no room for every type": {Length: 3, Lowercase: true, Uppercase: true, RequireEach: true},
	}
	for name, opts := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := generatePassword(opts); err == nil {
				t.Fatalf("generatePassword(%+v) = nil error", opts)
			}
		})
	}
}

func TestGenerateSafeSymbols(t *testing.T) {
	opts := allTypes
	opts.SafeSymbols = true
	opts.RequireEach = true
	opts.Length = 128

	pw, err := generatePassword(opts)
	if err != nil {
		t.Fatalf("generatePassword: %v", err)
	}
	if !strings.ContainsAny(pw.Value, safeSymbolChars) {
		t.Fatalf("%q has no safe symbol", pw.Value)
	}
	for _, r := range pw.Value {
		if strings.ContainsRune(lowercaseChars+uppercaseChars+digitChars, r) {
			continue
		}
		if !strings.ContainsRune(safeSymbolChars, r) {
			t.Fatalf("%q holds %q, which is not a safe symbol", pw.Value, r)
		}
	}
	want := len(lowercaseChars) + len(uppercaseChars) + len(digitChars) + len(safeSymbolChars)
	if pw.PoolSize != want {
		t.Fatalf("pool = %d, want %d", pw.PoolSize, want)
	}
	bits := float64(opts.Length) * math.Log2(float64(want))
	if math.Abs(pw.Entropy-bits) > 0.05 {
		t.Fatalf("entropy = %v, want about %v for the reduced pool", pw.Entropy, bits)
	}
}

func TestSafeSymbolsNeedsSymbols(t *testing.T) {
	opts := PasswordOptions{Length: 128, Lowercase: true, Uppercase: true, Digits: true, SafeSymbols: true}

	pw, err := generatePassword(opts)
	if err != nil {
		t.Fatalf("generatePassword: %v", err)
	}
	if strings.ContainsAny(pw.Value, symbolChars) {
		t.Fatalf("%q holds a symbol while symbols are off", pw.Value)
	}
	want := len(lowercaseChars) + len(uppercaseChars) + len(digitChars)
	if pw.PoolSize != want {
		t.Fatalf("pool = %d, want %d", pw.PoolSize, want)
	}
}

func TestSafeSymbolsIsAnOption(t *testing.T) {
	data, err := json.Marshal(PasswordOptions{})
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if _, ok := fields["safeSymbols"]; !ok {
		t.Fatalf("PasswordOptions has no safeSymbols option: %s", data)
	}
}
