package goflags

import (
	"fmt"
	"strings"
)

type EnumSliceVar struct {
	allowedTypes AllowdTypes
	value        *[]string
}

var enumSliceDefaultValues = make(map[*[]string]struct{})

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
	if _, ok := enumSliceDefaultValues[e.value]; ok {
		*e.value = nil
		delete(enumSliceDefaultValues, e.value)
	}
	*e.value = append(*e.value, values...)
	return nil
}
