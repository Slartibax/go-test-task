package main

import (
	"context"
	"slices"
	"testing"
	"time"
)

func TestCubeProcessesValuesAsTheyArrive(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	in := make(chan uint8)
	out := make(chan float64)
	cube(ctx, in, out)

	in <- 2
	got, ok := readOne(t, out)
	if !ok || got != 8 {
		t.Fatalf("cube(2) = %v, %t, want 8, true", got, ok)
	}

	in <- 3
	got, ok = readOne(t, out)
	if !ok || got != 27 {
		t.Fatalf("cube(3) = %v, %t, want 27, true", got, ok)
	}

	close(in)
	_, ok = readOne(t, out)
	if ok {
		t.Fatal("output stayed open after the input closed")
	}
}

func TestCubeConvertsBeforeCubing(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	in := make(chan uint8)
	out := make(chan float64)
	cube(ctx, in, out)

	go func() {
		defer close(in)
		for _, value := range []uint8{0, 1, 2, 5, 255} {
			in <- value
		}
	}()

	got := collect(t, out)
	want := []float64{0, 1, 8, 125, 16581375}
	if !slices.Equal(got, want) {
		t.Fatalf("cube() = %v, want %v", got, want)
	}
}

func TestCubeClosesOutputWithoutValues(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	tests := []struct {
		name string
		in   <-chan uint8
	}{
		{name: "closed input", in: closedInput()},
		{name: "nil input", in: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := make(chan float64)
			cube(ctx, tt.in, out)
			got := collect(t, out)
			if len(got) != 0 {
				t.Fatalf("cube() = %v, want no values", got)
			}
		})
	}
}

func TestCubeStopsWhenContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	in := make(chan uint8)
	out := make(chan float64)
	cube(ctx, in, out)
	cancel()

	collect(t, out)
}

func readOne(t *testing.T, out <-chan float64) (float64, bool) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	select {
	case value, ok := <-out:
		return value, ok
	case <-ctx.Done():
		t.Fatal("cube did not produce the next result")
	}

	return 0, false
}

func collect(t *testing.T, out <-chan float64) []float64 {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	var got []float64
	for {
		select {
		case <-ctx.Done():
			t.Fatal("cube did not close the output")
		case value, ok := <-out:
			if !ok {
				return got
			}
			got = append(got, value)
		}
	}
}

func closedInput() <-chan uint8 {
	in := make(chan uint8)
	close(in)
	return in
}
