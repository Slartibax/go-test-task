package main

import (
	"slices"
	"testing"
)

func TestOnlyInFirstKeepsExampleOrder(t *testing.T) {
	first := []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"}
	second := []string{"banana", "date", "fig"}
	want := []string{"apple", "cherry", "43", "lead", "gno1"}

	got := onlyInFirst(first, second)
	if !slices.Equal(got, want) {
		t.Fatalf("onlyInFirst() = %#v, want %#v", got, want)
	}
}

func TestOnlyInFirstKeepsDuplicatesFromFirst(t *testing.T) {
	got := onlyInFirst([]string{"apple", "pear", "apple"}, []string{"pear"})
	want := []string{"apple", "apple"}

	if !slices.Equal(got, want) {
		t.Fatalf("onlyInFirst() = %#v, want %#v", got, want)
	}
}

func TestOnlyInFirstRemovesEveryMatchingValue(t *testing.T) {
	got := onlyInFirst([]string{"banana", "apple", "banana"}, []string{"banana"})
	want := []string{"apple"}

	if !slices.Equal(got, want) {
		t.Fatalf("onlyInFirst() = %#v, want %#v", got, want)
	}
}

func TestOnlyInFirstComparesStringsExactly(t *testing.T) {
	got := onlyInFirst([]string{"Apple", "apple"}, []string{"apple"})
	want := []string{"Apple"}

	if !slices.Equal(got, want) {
		t.Fatalf("onlyInFirst() = %#v, want %#v", got, want)
	}
}

func TestOnlyInFirstReturnsEmptySlice(t *testing.T) {
	tests := []struct {
		name   string
		first  []string
		second []string
	}{
		{name: "empty first", first: nil, second: []string{"apple"}},
		{name: "both nil", first: nil, second: nil},
		{name: "everything excluded", first: []string{"apple"}, second: []string{"apple"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := onlyInFirst(tt.first, tt.second)
			if got == nil {
				t.Fatal("onlyInFirst() = nil, want empty slice")
			}
			if len(got) != 0 {
				t.Fatalf("onlyInFirst() = %#v, want empty slice", got)
			}
		})
	}
}

func TestOnlyInFirstCopiesFirstWhenSecondIsEmpty(t *testing.T) {
	first := []string{"apple", "pear"}

	got := onlyInFirst(first, nil)
	if !slices.Equal(got, []string{"apple", "pear"}) {
		t.Fatalf("onlyInFirst() = %#v, want original values", got)
	}

	first[0] = "changed"
	if got[0] != "apple" {
		t.Fatalf("got[0] = %q after input change, want apple", got[0])
	}

	got[1] = "changed-result"
	if first[1] != "pear" {
		t.Fatalf("first[1] = %q after result change, want pear", first[1])
	}
}
