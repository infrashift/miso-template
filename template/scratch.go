// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package template

import (
	"fmt"
	"maps"
	"slices"
	"sync"
)

// Scratch is a wrapper around a map which is used by the template.
type Scratch struct {
	mu     sync.RWMutex
	values map[string]any
}

// Key returns a boolean indicating whether the given key exists in the map.
func (s *Scratch) Key(k string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.values[k]
	return ok
}

// Get returns a value previously set by Add or Set
func (s *Scratch) Get(k string) any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.values[k]
}

// Set stores the value v at the key k. It will overwrite an existing value
// if present.
func (s *Scratch) Set(k string, v any) string {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.init()
	s.values[k] = ownMap(v)
	return ""
}

// SetX behaves the same as Set, except it will not overwrite existing keys if
// already present.
func (s *Scratch) SetX(k string, v any) string {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.init()
	if _, ok := s.values[k]; !ok {
		s.values[k] = ownMap(v)
	}
	return ""
}

// MapSet stores the value v into a key mk in the map named k.
func (s *Scratch) MapSet(k, mk string, v any) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.init()
	return "", s.mapSet(k, mk, v, true)
}

// MapSetX behaves the same as MapSet, except it will not overwrite the map
// key if it already exists.
func (s *Scratch) MapSetX(k, mk string, v any) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.init()

	return "", s.mapSet(k, mk, v, false)
}

// mapSet sets the value in the map. It replaces a value only if overwrite is
// true. The caller has the lock.
func (s *Scratch) mapSet(k, mk string, v any, overwrite bool) error {
	if _, ok := s.values[k]; !ok {
		s.values[k] = make(map[string]any)
	}
	typed, ok := s.values[k].(map[string]any)
	if !ok {
		return fmt.Errorf("%q is not a map", k)
	}
	if _, ok := typed[mk]; overwrite || !ok {
		typed[mk] = v
	}
	return nil
}

// MapValues returns the list of values in the map sorted by key.
func (s *Scratch) MapValues(k string) ([]any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.init()

	typed, ok := s.values[k].(map[string]any)
	if !ok {
		return nil, nil
	}
	sorted := make([]any, 0, len(typed))
	for _, key := range slices.Sorted(maps.Keys(typed)) {
		sorted = append(sorted, typed[key])
	}
	return sorted, nil
}

// ownMap copies a map, because MapSet can change it. The map can be in the data
// of a query, and all the templates use that data.
func ownMap(v any) any {
	if m, ok := v.(map[string]any); ok {
		return maps.Clone(m)
	}
	return v
}

// init initializes the scratch.
func (s *Scratch) init() {
	if s.values == nil {
		s.values = make(map[string]any)
	}
}
