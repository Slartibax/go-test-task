package main

import (
	"slices"
	"testing"
)

func TestIntersectionMatchesTaskExample(t *testing.T) {
	gotOK, got := intersection([]int{65, 3, 58, 678, 64}, []int{64, 2, 3, 43})
	want := []int{64, 3}

	if !gotOK {
		t.Fatal("intersection() ok = false, want true")
	}
	if !slices.Equal(got, want) {
		t.Fatalf("intersection() = %#v, want %#v", got, want)
	}
}

func TestIntersectionFollowsSecondSliceOrder(t *testing.T) {
	gotOK, got := intersection([]int{1, 2, 3}, []int{3, 1})
	want := []int{3, 1}

	if !gotOK {
		t.Fatal("intersection() ok = false, want true")
	}
	if !slices.Equal(got, want) {
		t.Fatalf("intersection() = %#v, want %#v", got, want)
	}
}

func TestIntersectionReturnsEmptySliceWhenNothingMatches(t *testing.T) {
	tests := []struct {
		name   string
		first  []int
		second []int
	}{
		{name: "different values", first: []int{7}, second: []int{8, 8}},
		{name: "both nil", first: nil, second: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotOK, got := intersection(tt.first, tt.second)
			if gotOK {
				t.Fatal("intersection() ok = true, want false")
			}
			if got == nil {
				t.Fatal("intersection() = nil, want empty slice")
			}
			if len(got) != 0 {
				t.Fatalf("intersection() = %#v, want empty slice", got)
			}
		})
	}
}

func TestIntersectionKeepsEachCommonValueOnce(t *testing.T) {
	gotOK, got := intersection([]int{5, 5, 0}, []int{0, 5, 0, -1})
	want := []int{0, 5}

	if !gotOK {
		t.Fatal("intersection() ok = false, want true")
	}
	if !slices.Equal(got, want) {
		t.Fatalf("intersection() = %#v, want %#v", got, want)
	}
}

func TestIntersectionKeepsIndependentSlice(t *testing.T) {
	first := []int{1, 2}
	second := []int{2, 1}

	gotOK, got := intersection(first, second)
	if !gotOK {
		t.Fatal("intersection() ok = false, want true")
	}

	first[0] = 9
	second[0] = 8
	if !slices.Equal(got, []int{2, 1}) {
		t.Fatalf("intersection() = %#v after input change, want [2 1]", got)
	}

	got[0] = 7
	if first[1] != 2 {
		t.Fatalf("first[1] = %d after result change, want 2", first[1])
	}
	if second[1] != 1 {
		t.Fatalf("second[1] = %d after result change, want 1", second[1])
	}
}
