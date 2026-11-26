package main

import "maps"

// StringIntMap stores string-to-int pairs.
// The zero value is ready for reads and for the first Add.
type StringIntMap struct {
	data map[string]int
}

// Add stores value under key and replaces a value already stored for that key.
func (m *StringIntMap) Add(key string, value int) {
	if m.data == nil {
		m.data = make(map[string]int)
	}
	m.data[key] = value
}

// Remove deletes key. A missing key is left unchanged.
func (m *StringIntMap) Remove(key string) {
	delete(m.data, key)
}

// Copy returns a new map with the same pairs.
func (m *StringIntMap) Copy() map[string]int {
	copied := make(map[string]int, len(m.data))
	maps.Copy(copied, m.data)

	return copied
}

// Exists reports whether key is present.
func (m *StringIntMap) Exists(key string) bool {
	_, ok := m.data[key]
	return ok
}

// Get returns the value stored for key and whether the key is present.
func (m *StringIntMap) Get(key string) (int, bool) {
	value, ok := m.data[key]
	return value, ok
}
