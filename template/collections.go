// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package template

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"dario.cat/mergo"
	dep "github.com/infrashift/miso-template/dependency"
)

// copyMap copies a map and the maps in it. The data of a query can contain the
// map, and all the templates use the same data.
func copyMap(source map[string]any) map[string]any {
	result := maps.Clone(source)
	todo := []map[string]any{result}
	for len(todo) > 0 {
		last := len(todo) - 1
		current := todo[last]
		todo = todo[:last]
		for key, value := range current {
			if child, ok := value.(map[string]any); ok {
				child = maps.Clone(child)
				current[key] = child
				todo = append(todo, child)
			}
		}
	}
	return result
}

// mergeMap is the template function mergeMap. The values of dstMap have priority.
func mergeMap(dstMap, srcMap map[string]any) (map[string]any, error) {
	result := copyMap(dstMap)
	if err := mergo.Map(&result, copyMap(srcMap)); err != nil {
		return nil, err
	}
	return result, nil
}

// mergeMapWithOverride is the template function mergeMapWithOverride. The values
// of srcMap have priority.
func mergeMapWithOverride(dstMap, srcMap map[string]any) (map[string]any, error) {
	result := copyMap(dstMap)
	if err := mergo.Map(&result, copyMap(srcMap), mergo.WithOverride); err != nil {
		return nil, err
	}
	return result, nil
}

// explode is the template function explode. It changes a list of pairs to maps in
// maps.
func explode(pairs []*dep.KeyPair) (map[string]any, error) {
	result := make(map[string]any)
	for _, pair := range pairs {
		if err := setPath(result, pair.Key, pair.Value); err != nil {
			return nil, fmt.Errorf("explode: %w", err)
		}
	}
	return result, nil
}

// explodeMap is the template function explodeMap. It changes a map with paths as
// keys to maps in maps.
func explodeMap(source map[string]any) (map[string]any, error) {
	source = copyMap(source)
	result := make(map[string]any)
	for _, path := range slices.Sorted(maps.Keys(source)) {
		if err := setPath(result, path, source[path]); err != nil {
			return nil, fmt.Errorf("explodeMap: %w", err)
		}
	}
	return result, nil
}

// setPath puts a value in maps in maps. Each part of the path is a key. It
// ignores a path that ends with a slash.
func setPath(m map[string]any, path string, value any) error {
	parts := strings.Split(path, "/")
	last := len(parts) - 1
	for _, part := range parts[:last] {
		if _, ok := m[part]; !ok {
			m[part] = make(map[string]any)
		}
		next, ok := m[part].(map[string]any)
		if !ok {
			return fmt.Errorf("not a map: %q: %q already has a non-map value", path, part)
		}
		m = next
	}
	if parts[last] != "" {
		m[parts[last]] = value
	}
	return nil
}

// in is the template function in. It searches a value in a list, or a text in a
// text.
func in(l, v any) (bool, error) {
	list, value := reflect.ValueOf(l), reflect.ValueOf(v)
	if !list.IsValid() || !value.IsValid() {
		return false, nil
	}
	if list.Kind() == reflect.String {
		return value.Type() == list.Type() && strings.Contains(list.String(), value.String()), nil
	}
	if list.Kind() != reflect.Slice && list.Kind() != reflect.Array {
		return false, nil
	}
	for i := range list.Len() {
		if sameValue(list.Index(i), value) {
			return true, nil
		}
	}
	return false, nil
}

// sameValue compares two numbers of the same kind or two texts.
func sameValue(element, value reflect.Value) bool {
	if element.Kind() == reflect.Interface {
		element = element.Elem()
	}
	switch {
	case !element.IsValid():
		return false
	case element.CanInt() && value.CanInt():
		return element.Int() == value.Int()
	case element.CanFloat() && value.CanFloat():
		return element.Float() == value.Float()
	}
	return element.Kind() == reflect.String && element.Type() == value.Type() && element.String() == value.String()
}

// contains is the template function contains. It has the arguments of in in the
// opposite order, for a pipe: {{ list | contains "text" }}.
func contains(v, l any) (bool, error) {
	return in(l, v)
}

// countIn counts the values that are in the list.
func countIn(values []any, list any) (int, error) {
	count := 0
	for _, value := range values {
		ok, err := in(list, value)
		if err != nil {
			return 0, err
		}
		if ok {
			count++
		}
	}
	return count, nil
}

// containsAll is true if all the values are in the list.
func containsAll(values []any, list any) (bool, error) {
	count, err := countIn(values, list)
	return count == len(values), err
}

// containsAny is true if one value or more are in the list.
func containsAny(values []any, list any) (bool, error) {
	count, err := countIn(values, list)
	return count > 0, err
}

// containsNone is true if no value is in the list.
func containsNone(values []any, list any) (bool, error) {
	count, err := countIn(values, list)
	return count == 0, err
}

// containsNotAll is true if one value or more are not in the list.
func containsNotAll(values []any, list any) (bool, error) {
	count, err := countIn(values, list)
	return count < len(values), err
}

// byKey is the template function byKey. It groups the pairs by the first part of
// their keys, and it removes that part from the keys. It ignores a key that has
// only one part.
func byKey(pairs []*dep.KeyPair) (map[string]map[string]*dep.KeyPair, error) {
	groups := make(map[string]map[string]*dep.KeyPair)
	for _, pair := range pairs {
		top, key, ok := strings.Cut(pair.Key, "/")
		if !ok || key == "" {
			continue
		}
		if groups[top] == nil {
			groups[top] = make(map[string]*dep.KeyPair)
		}
		renamed := *pair
		renamed.Key = key
		groups[top][key] = &renamed
	}
	return groups, nil
}

// byPort is the template function byPort. It groups services by their port.
func byPort(in any) (map[int][]any, error) {
	groups := make(map[int][]any)
	switch typed := in.(type) {
	case nil:
	case []*dep.CatalogService:
		for _, s := range typed {
			groups[s.ServicePort] = append(groups[s.ServicePort], s)
		}
	case []*dep.HealthService:
		for _, s := range typed {
			groups[s.Port] = append(groups[s.Port], s)
		}
	default:
		return nil, fmt.Errorf("byPort: wrong argument type %T", in)
	}
	return groups, nil
}

// byTag is the template function byTag. It groups services by their tags. A
// service with many tags is in many groups.
func byTag(in any) (map[string][]any, error) {
	groups := make(map[string][]any)
	switch typed := in.(type) {
	case nil:
	case []*dep.CatalogSnippet:
		for _, s := range typed {
			addToGroups(groups, s.Tags, s)
		}
	case []*dep.CatalogService:
		for _, s := range typed {
			addToGroups(groups, s.ServiceTags, s)
		}
	case []*dep.HealthService:
		for _, s := range typed {
			addToGroups(groups, s.Tags, s)
		}
	default:
		return nil, fmt.Errorf("byTag: wrong argument type %T", in)
	}
	return groups, nil
}

// addToGroups adds a service to the group of each tag.
func addToGroups(groups map[string][]any, tags []string, service any) {
	for _, tag := range tags {
		groups[tag] = append(groups[tag], service)
	}
}

// byMeta is the template function byMeta. It groups services by the values of
// one or more metadata keys. A comma separates the keys. A key with the suffix
// |int has a number as its value.
func byMeta(meta string, services []*dep.HealthService) (map[string][]*dep.HealthService, error) {
	groups := make(map[string][]*dep.HealthService)
	names := strings.Split(meta, ",")
	for _, s := range services {
		parts := make([]string, 0, len(names))
		for _, name := range names {
			part, err := metaPart(s.ServiceMeta, name)
			if err != nil {
				return nil, err
			}
			parts = append(parts, part)
		}
		key := strings.Join(parts, "_")
		groups[key] = append(groups[key], s)
	}
	return groups, nil
}

// metaPart gives the part of a group name for one metadata key.
func metaPart(meta map[string]string, name string) (string, error) {
	key, isNumber := strings.CutSuffix(name, "|int")
	value := meta[key]
	if isNumber {
		if value == "" {
			value = "0"
		}
		number, err := strconv.Atoi(value)
		if err != nil {
			return "", fmt.Errorf("cannot parse %v as number: %w", value, err)
		}
		value = fmt.Sprintf("%05d", number)
	}
	if value == "" {
		value = fmt.Sprintf("_no_%s_", key)
	}
	return strings.Map(nameRune, value), nil
}

// nameRune changes each character that cannot be in a group name to "_".
func nameRune(r rune) rune {
	switch {
	case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-':
		return r
	}
	return '_'
}
