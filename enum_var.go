package goflags

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

type EnumVariable int8

func (e *EnumVariable) String() string {
	return fmt.Sprintf("%v", *e)
}

type AllowdTypes map[string]EnumVariable

func (a AllowdTypes) String() string {
	// Sorted, because ranging over the map gives a different order from one
	// call to the next, which makes both the help output and the "allowed
	// values are" error text unstable.
	return strings.Join(slices.Sorted(maps.Keys(a)), ", ")
}

// namesOf returns the allowed names that map to value, sorted for the same
// reason as String: ranging over the map alone would pick them in a different
// order on every run.
func (a AllowdTypes) namesOf(value EnumVariable) []string {
	var names []string
	for _, name := range slices.Sorted(maps.Keys(a)) {
		if a[name] == value {
			names = append(names, name)
		}
	}
	return names
}

type EnumVar struct {
	allowedTypes AllowdTypes
	value        *string
}

func (e *EnumVar) String() string {
	if e.value != nil {
		return *e.value
	}
	return ""
}

func (e *EnumVar) Set(value string) error {
	_, ok := e.allowedTypes[value]
	if !ok {
		return fmt.Errorf("allowed values are %v", e.allowedTypes.String())
	}
	*e.value = value
	return nil
}
