package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
)

const salt = "go-2026"

type sample struct {
	numDecimal     int
	numOctal       int
	numHexadecimal int
	pi             float64
	name           string
	isActive       bool
	complexNum     complex64
}

func newSample() sample {
	return sample{
		numDecimal:     42,
		numOctal:       0o52,
		numHexadecimal: 0x2A,
		pi:             3.14,
		name:           "Golang",
		isActive:       true,
		complexNum:     1 + 2i,
	}
}

func typeName(value any) string {
	return fmt.Sprintf("%T", value)
}

func formatSample(s sample) string {
	return strconv.FormatInt(int64(s.numDecimal), 10) +
		strconv.FormatInt(int64(s.numOctal), 10) +
		strconv.FormatInt(int64(s.numHexadecimal), 10) +
		strconv.FormatFloat(s.pi, 'f', -1, 64) +
		s.name +
		strconv.FormatBool(s.isActive) +
		strconv.FormatComplex(complex128(s.complexNum), 'f', -1, 64)
}

func toRunes(value string) []rune {
	return []rune(value)
}

func withMiddleSalt(data []rune, saltValue string) []rune {
	middle := len(data) / 2
	result := make([]rune, 0, len(data)+len([]rune(saltValue)))
	result = append(result, data[:middle]...)
	result = append(result, []rune(saltValue)...)
	result = append(result, data[middle:]...)

	return result
}

func sha256Hex(data []rune) string {
	sum := sha256.Sum256([]byte(string(data)))
	return hex.EncodeToString(sum[:])
}

func main() {
	s := newSample()
	values := []struct {
		name  string
		value any
	}{
		{name: "numDecimal", value: s.numDecimal},
		{name: "numOctal", value: s.numOctal},
		{name: "numHexadecimal", value: s.numHexadecimal},
		{name: "pi", value: s.pi},
		{name: "name", value: s.name},
		{name: "isActive", value: s.isActive},
		{name: "complexNum", value: s.complexNum},
	}

	for _, item := range values {
		fmt.Printf("%s: value=%v type=%s\n", item.name, item.value, typeName(item.value))
	}

	joined := formatSample(s)
	runes := toRunes(joined)
	salted := withMiddleSalt(runes, salt)

	fmt.Println("joined string:", joined)
	fmt.Println("runes:", runes)
	fmt.Println("salted string:", string(salted))
	fmt.Println("sha256:", sha256Hex(salted))
}
