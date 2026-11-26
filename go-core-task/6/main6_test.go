package main

import (
	"context"
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

func TestRandomNumbersUsesUnbufferedChannel(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	numbers := randomNumbers(ctx, sequenceRand(1, 2))
	if cap(numbers) != 0 {
		t.Fatalf("cap(randomNumbers()) = %d, want 0", cap(numbers))
	}
}

func TestRandomNumbersRepeatsSeededSequence(t *testing.T) {
	first := readNumbers(t, sequenceRand(1, 2), 5)
	second := readNumbers(t, sequenceRand(1, 2), 5)

	if !slices.Equal(first, second) {
		t.Fatalf("same seed produced %v and %v", first, second)
	}
	for _, value := range first {
		if value < 0 || value >= 100 {
			t.Fatalf("randomNumbers() value = %d, want range [0, 100)", value)
		}
	}

	other := readNumbers(t, sequenceRand(3, 4), 5)
	if slices.Equal(first, other) {
		t.Fatalf("different seeds produced the same sequence %v", first)
	}
}

func TestRandomNumbersStopsWithoutReceiver(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	numbers := randomNumbers(ctx, sequenceRand(1, 2))
	cancel()

	waitForClose(t, numbers)
}

func readNumbers(t *testing.T, r *rand.Rand, count int) []int {
	t.Helper()

	ctx, cancel := context.WithCancel(t.Context())
	numbers := randomNumbers(ctx, r)
	got := make([]int, 0, count)
	for len(got) < count {
		select {
		case <-t.Context().Done():
			t.Fatal(t.Context().Err())
		case value, ok := <-numbers:
			if !ok {
				t.Fatal("channel closed before enough numbers")
			}
			got = append(got, value)
		}
	}

	cancel()
	waitForClose(t, numbers)

	return got
}

func waitForClose(t *testing.T, numbers <-chan int) {
	t.Helper()

	waitCtx, stopWait := context.WithTimeout(t.Context(), time.Second)
	defer stopWait()

	for {
		select {
		case <-waitCtx.Done():
			t.Fatal("generator did not close the channel")
		case _, ok := <-numbers:
			if !ok {
				return
			}
		}
	}
}
