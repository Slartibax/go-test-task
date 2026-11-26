package main

import (
	"fmt"
	"math/rand/v2"
	"time"
)

func sequenceRand(seed1, seed2 uint64) *rand.Rand {
	// The task needs a reproducible sequence. crypto/rand cannot be seeded for the tests.
	return rand.New(rand.NewPCG(seed1, seed2)) //nolint:gosec // G404: reproducible exercise sequence, not a cryptographic secret
}

func newOriginalSlice(r *rand.Rand) []int {
	result := make([]int, 10)
	for i := range result {
		result[i] = r.IntN(100)
	}

	return result
}

func sliceExample(values []int) []int {
	result := make([]int, 0)
	for _, value := range values {
		if value%2 == 0 {
			result = append(result, value)
		}
	}

	return result
}

func addElements(values []int, element int) []int {
	result := make([]int, len(values), len(values)+1)
	copy(result, values)

	return append(result, element)
}

func copySlice(values []int) []int {
	result := make([]int, len(values))
	copy(result, values)

	return result
}

func removeElement(values []int, index int) []int {
	if index < 0 || index >= len(values) {
		panic("index out of range")
	}

	result := make([]int, 0, len(values)-1)
	result = append(result, values[:index]...)
	result = append(result, values[index+1:]...)

	return result
}

func main() {
	seed := uint64(time.Now().UnixNano())
	original := newOriginalSlice(sequenceRand(seed, seed^0x9e3779b97f4a7c15))
	fmt.Println("original:", original)

	evens := sliceExample(original)
	fmt.Println("evens:", evens)
	fmt.Println("original after evens:", original)

	added := addElements(original, 100)
	fmt.Println("added:", added)
	fmt.Println("original after add:", original)

	copied := copySlice(original)
	if len(original) > 0 {
		original[0] += 1000
	}
	fmt.Println("copy after original change:", copied)
	fmt.Println("original after change:", original)

	if len(original) > 2 {
		removed := removeElement(original, 2)
		fmt.Println("removed index 2:", removed)
		fmt.Println("original after remove:", original)
	}
}
