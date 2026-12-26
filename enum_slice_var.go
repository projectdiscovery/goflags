package goflags

import (
	"fmt"
	"strings"
)

type EnumSliceVar struct {
	allowedTypes AllowdTypes
	value        *[]string
	// changed is set once value holds values given by the user, not the defaults
	changed bool
}

func (e *EnumSliceVar) String() string {
	if e.value != nil {
		return strings.Join(*e.value, ",")
	}
	return ""
}

func (e *EnumSliceVar) Set(value string) error {
	values := strings.Split(value, ",")
	for i, v := range values {
		v = strings.TrimSpace(v)
		values[i] = v
		_, ok := e.allowedTypes[v]
		if !ok {
			return fmt.Errorf("allowed values are %v", e.allowedTypes.String())
		}
	}
	// if new values are provided, we remove default ones
	if !e.changed {
		*e.value = nil
		e.changed = true
	}
	*e.value = append(*e.value, values...)
	return nil
}
