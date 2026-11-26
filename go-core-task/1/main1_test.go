package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
)

func TestNewSampleKeepsValuesAndTypes(t *testing.T) {
	s := newSample()

	if s.numDecimal != 42 {
		t.Fatalf("decimal number = %d, want 42", s.numDecimal)
	}
	if s.numOctal != 42 {
		t.Fatalf("octal number = %d, want 42", s.numOctal)
	}
	if s.numHexadecimal != 42 {
		t.Fatalf("hexadecimal number = %d, want 42", s.numHexadecimal)
	}

	typeTests := []struct {
		name string
		got  string
		want string
	}{
		{name: "decimal", got: typeName(s.numDecimal), want: fmt.Sprintf("%T", s.numDecimal)},
		{name: "octal", got: typeName(s.numOctal), want: fmt.Sprintf("%T", s.numOctal)},
		{name: "hexadecimal", got: typeName(s.numHexadecimal), want: fmt.Sprintf("%T", s.numHexadecimal)},
		{name: "float64", got: typeName(s.pi), want: fmt.Sprintf("%T", s.pi)},
		{name: "string", got: typeName(s.name), want: fmt.Sprintf("%T", s.name)},
		{name: "bool", got: typeName(s.isActive), want: fmt.Sprintf("%T", s.isActive)},
		{name: "complex64", got: typeName(s.complexNum), want: fmt.Sprintf("%T", s.complexNum)},
	}

	for _, tt := range typeTests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Fatalf("typeName() = %q, want %q", tt.got, tt.want)
			}
		})
	}
}

func TestFormatSampleJoinsValuesInTaskOrder(t *testing.T) {
	got := formatSample(newSample())
	want := "4242423.14Golangtrue(1+2i)"

	if got != want {
		t.Fatalf("formatSample() = %q, want %q", got, want)
	}
	if !strings.Contains(got, "3.14") {
		t.Fatalf("formatSample() = %q, want float64 value formatted as 3.14", got)
	}
	if !strings.Contains(got, "true") {
		t.Fatalf("formatSample() = %q, want bool value formatted as true", got)
	}
	if !strings.Contains(got, "(1+2i)") {
		t.Fatalf("formatSample() = %q, want complex64 value formatted as (1+2i)", got)
	}
}

func TestToRunesUsesUnicodeCodePoints(t *testing.T) {
	got := toRunes("яz")

	if len(got) != 2 {
		t.Fatalf("len(toRunes(\"яz\")) = %d, want 2", len(got))
	}
	if len("яz") != 3 {
		t.Fatalf("test setup expected UTF-8 byte length 3, got %d", len("яz"))
	}
}

func TestWithMiddleSaltInsertsSaltByRuneIndex(t *testing.T) {
	tests := []struct {
		name string
		data string
		want string
	}{
		{name: "even length", data: "abcd", want: "abgo-2026cd"},
		{name: "odd length", data: "abc", want: "ago-2026bc"},
		{name: "empty", data: "", want: "go-2026"},
		{name: "multibyte rune", data: "яz", want: "яgo-2026z"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := string(withMiddleSalt([]rune(tt.data), salt))
			if got != tt.want {
				t.Fatalf("withMiddleSalt(%q) = %q, want %q", tt.data, got, tt.want)
			}
		})
	}
}

func TestSHA256HexHashesSaltedRunesAsUTF8(t *testing.T) {
	salted := "abgo-2026cd"
	sum := sha256.Sum256([]byte(salted))
	want := hex.EncodeToString(sum[:])

	got := sha256Hex(withMiddleSalt([]rune("abcd"), salt))
	if got != want {
		t.Fatalf("sha256Hex() = %q, want %q", got, want)
	}
	if len(got) != 64 {
		t.Fatalf("len(sha256Hex()) = %d, want 64", len(got))
	}

	endSaltSum := sha256.Sum256([]byte("abcd" + salt))
	if got == hex.EncodeToString(endSaltSum[:]) {
		t.Fatal("sha256Hex() matched hash with salt at the end, want middle salt")
	}
}
