package main

import (
	"slices"
	"testing"
)

func TestNewOriginalSliceIsDeterministicForSeed(t *testing.T) {
	first := newOriginalSlice(sequenceRand(1, 2))
	second := newOriginalSlice(sequenceRand(1, 2))

	if len(first) != 10 {
		t.Fatalf("len(newOriginalSlice()) = %d, want 10", len(first))
	}
	for _, value := range first {
		if value < 0 || value >= 100 {
			t.Fatalf("newOriginalSlice() value = %d, want range [0, 100)", value)
		}
	}
	if !slices.Equal(first, second) {
		t.Fatalf("same seed produced %v and %v", first, second)
	}

	other := newOriginalSlice(sequenceRand(3, 4))
	if slices.Equal(first, other) {
		t.Fatalf("different seeds produced the same sequence %v", first)
	}
}

func TestSliceExampleKeepsEvenValuesInOrder(t *testing.T) {
	values := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	got := sliceExample(values)
	want := []int{2, 4, 6, 8, 10}

	if !slices.Equal(got, want) {
		t.Fatalf("sliceExample() = %v, want %v", got, want)
	}
	if !slices.Equal(values, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}) {
		t.Fatalf("sliceExample() mutated input to %v", values)
	}
}

func TestSliceExampleKeepsNegativeEvensAndZero(t *testing.T) {
	got := sliceExample([]int{-3, -2, 0, 1, 2})
	want := []int{-2, 0, 2}

	if !slices.Equal(got, want) {
		t.Fatalf("sliceExample() = %v, want %v", got, want)
	}
}

func TestSliceExampleReturnsEmptyForOddValues(t *testing.T) {
	got := sliceExample([]int{1, 3, 5})

	if len(got) != 0 {
		t.Fatalf("sliceExample() = %v, want empty slice", got)
	}
}

func TestAddElementsDoesNotWriteIntoSpareCapacity(t *testing.T) {
	base := []int{1, 2, 3}
	view := base[:2]

	got := addElements(view, 9)

	if !slices.Equal(got, []int{1, 2, 9}) {
		t.Fatalf("addElements() = %v, want [1 2 9]", got)
	}
	if !slices.Equal(view, []int{1, 2}) {
		t.Fatalf("addElements() mutated view to %v", view)
	}
	if base[2] != 3 {
		t.Fatalf("base[2] = %d, want 3", base[2])
	}
}

func TestCopySliceKeepsIndependentArray(t *testing.T) {
	original := []int{1, 2, 3}
	copied := copySlice(original)

	original[0] = 9
	if copied[0] != 1 {
		t.Fatalf("copied[0] = %d after original change, want 1", copied[0])
	}

	copied[1] = 8
	if original[1] != 2 {
		t.Fatalf("original[1] = %d after copy change, want 2", original[1])
	}
}

func TestRemoveElementDropsIndexAndPreservesOrder(t *testing.T) {
	tests := []struct {
		name  string
		index int
		want  []int
	}{
		{name: "first", index: 0, want: []int{2, 3, 4}},
		{name: "middle", index: 1, want: []int{1, 3, 4}},
		{name: "last", index: 3, want: []int{1, 2, 3}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := removeElement([]int{1, 2, 3, 4}, tt.index)
			if !slices.Equal(got, tt.want) {
				t.Fatalf("removeElement() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRemoveElementDoesNotWriteIntoSpareCapacity(t *testing.T) {
	base := []int{1, 2, 3, 4, 5}
	view := base[:3]

	got := removeElement(view, 1)

	if !slices.Equal(got, []int{1, 3}) {
		t.Fatalf("removeElement() = %v, want [1 3]", got)
	}
	if !slices.Equal(base, []int{1, 2, 3, 4, 5}) {
		t.Fatalf("removeElement() mutated base to %v", base)
	}
}

func TestRemoveElementPanicsOnBadIndex(t *testing.T) {
	values := []int{1, 2, 3}
	tests := []struct {
		name  string
		index int
	}{
		{name: "negative", index: -1},
		{name: "length", index: len(values)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("expected panic")
				}
			}()

			removeElement(values, tt.index)
		})
	}
}
