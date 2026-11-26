package main

import (
	"context"
	"maps"
	"testing"
	"time"
)

func TestMergeUsesUnbufferedChannel(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	input := make(chan int)
	defer close(input)

	merged := merge(ctx, input)
	if cap(merged) != 0 {
		t.Fatalf("cap(merge()) = %d, want 0", cap(merged))
	}
}

func TestMergeKeepsOrderInsideEachInput(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	got := collect(t, merge(ctx, send(1, 2), send(10, 20)))
	want := map[int]int{1: 1, 2: 1, 10: 1, 20: 1}
	if !maps.Equal(countValues(got), want) {
		t.Fatalf("merge() = %v, want one of each of 1, 2, 10, 20", got)
	}
	if indexOf(got, 1) > indexOf(got, 2) || indexOf(got, 10) > indexOf(got, 20) {
		t.Fatalf("merge() = %v, want 1 before 2 and 10 before 20", got)
	}
}

func TestMergeKeepsDuplicateValues(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	got := collect(t, merge(ctx, send(7), send(7)))
	if !maps.Equal(countValues(got), map[int]int{7: 2}) {
		t.Fatalf("merge() = %v, want two 7s", got)
	}
}

func TestMergeClosesAfterClosedInputs(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	closed := make(chan int)
	close(closed)

	got := collect(t, merge(ctx, closed, send(4)))
	if !maps.Equal(countValues(got), map[int]int{4: 1}) {
		t.Fatalf("merge() = %v, want [4]", got)
	}
}

func TestMergeClosesWithoutValues(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	tests := []struct {
		name   string
		inputs []<-chan int
	}{
		{name: "no channels", inputs: nil},
		{name: "nil channel", inputs: []<-chan int{nil}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := collect(t, merge(ctx, tt.inputs...))
			if len(got) != 0 {
				t.Fatalf("merge() = %v, want no values", got)
			}
		})
	}
}

func TestMergeStopsWhenContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	left := make(chan int)
	right := make(chan int)
	merged := merge(ctx, left, right)
	cancel()

	collect(t, merged)
}

func collect(t *testing.T, numbers <-chan int) []int {
	t.Helper()

	waitCtx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	var got []int
	for {
		select {
		case <-waitCtx.Done():
			t.Fatal("merge did not close the channel")
		case value, ok := <-numbers:
			if !ok {
				return got
			}
			got = append(got, value)
		}
	}
}

func send(values ...int) <-chan int {
	out := make(chan int, len(values))
	for _, value := range values {
		out <- value
	}
	close(out)

	return out
}

func countValues(values []int) map[int]int {
	counts := make(map[int]int, len(values))
	for _, value := range values {
		counts[value]++
	}

	return counts
}

func indexOf(values []int, target int) int {
	for index, value := range values {
		if value == target {
			return index
		}
	}

	return -1
}
