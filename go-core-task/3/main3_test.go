package main

import (
	"maps"
	"testing"
)

func TestAddOnZeroValueStoresValue(t *testing.T) {
	var pairs StringIntMap

	pairs.Add("a", 1)
	got, ok := pairs.Get("a")
	if !ok || got != 1 {
		t.Fatalf("Get(a) = %d, %t, want 1, true", got, ok)
	}
}

func TestZeroValueIsAStoredValue(t *testing.T) {
	var pairs StringIntMap

	pairs.Add("zero", 0)
	if !pairs.Exists("zero") {
		t.Fatal("Exists(zero) = false, want true")
	}

	got, ok := pairs.Get("zero")
	if !ok || got != 0 {
		t.Fatalf("Get(zero) = %d, %t, want 0, true", got, ok)
	}

	if pairs.Exists("missing") {
		t.Fatal("Exists(missing) = true, want false")
	}
	got, ok = pairs.Get("missing")
	if ok || got != 0 {
		t.Fatalf("Get(missing) = %d, %t, want 0, false", got, ok)
	}
}

func TestAddReplacesExistingKey(t *testing.T) {
	var pairs StringIntMap

	pairs.Add("a", 1)
	pairs.Add("a", 2)

	got, ok := pairs.Get("a")
	if !ok || got != 2 {
		t.Fatalf("Get(a) = %d, %t, want 2, true", got, ok)
	}
}

func TestRemoveDeletesExistingKeyAndIgnoresMissing(t *testing.T) {
	var pairs StringIntMap
	pairs.Add("a", 1)
	pairs.Add("b", 2)

	pairs.Remove("missing")
	pairs.Remove("a")

	if pairs.Exists("a") {
		t.Fatal("Exists(a) = true after Remove, want false")
	}
	got, ok := pairs.Get("b")
	if !ok || got != 2 {
		t.Fatalf("Get(b) = %d, %t, want 2, true", got, ok)
	}
}

func TestCopyIsIndependentFromOriginal(t *testing.T) {
	var pairs StringIntMap
	pairs.Add("a", 1)
	pairs.Add("b", 2)

	copied := pairs.Copy()
	pairs.Add("a", 9)
	pairs.Add("c", 3)
	copied["b"] = 8
	copied["d"] = 4

	got, ok := pairs.Get("b")
	if !ok || got != 2 {
		t.Fatalf("Get(b) = %d, %t after copy change, want 2, true", got, ok)
	}
	if _, exists := copied["c"]; exists {
		t.Fatal("copy contains c added to the original")
	}
	if !maps.Equal(copied, map[string]int{"a": 1, "b": 8, "d": 4}) {
		t.Fatalf("copy = %v, want map[a:1 b:8 d:4]", copied)
	}
}

func TestCopyOfZeroValueIsWritable(t *testing.T) {
	var pairs StringIntMap

	copied := pairs.Copy()
	if copied == nil {
		t.Fatal("Copy() = nil, want empty map")
	}
	if len(copied) != 0 {
		t.Fatalf("len(Copy()) = %d, want 0", len(copied))
	}

	copied["a"] = 1
	if pairs.Exists("a") {
		t.Fatal("writing to the copy changed the original")
	}
}
