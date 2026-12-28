package goflags

import (
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
)

var enumSliceData []string

func TestEnumSliceVar(t *testing.T) {
	t.Run("Test with single value", func(t *testing.T) {
		flagSet := NewFlagSet()
		flagSet.EnumSliceVar(&enumSliceData, "enum", []EnumVariable{Type1}, "enum", AllowdTypes{"type1": Type1, "type2": Type2})
		os.Args = []string{
			os.Args[0],
			"--enum", "type1",
		}
		err := flagSet.Parse()
		assert.Nil(t, err)
		assert.Equal(t, []string{"type1"}, enumSliceData)
	})

	t.Run("Test with multiple value", func(t *testing.T) {
		flagSet := NewFlagSet()
		flagSet.EnumSliceVar(&enumSliceData, "enum", []EnumVariable{Type1}, "enum", AllowdTypes{"type1": Type1, "type2": Type2})
		os.Args = []string{
			os.Args[0],
			"--enum", "type1,type2",
		}
		err := flagSet.Parse()
		assert.Nil(t, err)
		assert.Equal(t, []string{"type1", "type2"}, enumSliceData)
	})

	t.Run("Test with spaces around values", func(t *testing.T) {
		flagSet := NewFlagSet()
		flagSet.EnumSliceVar(&enumSliceData, "enum", []EnumVariable{Type1}, "enum", AllowdTypes{"type1": Type1, "type2": Type2})
		// Set goes through the same flag.Value as Parse, but returns the
		// error instead of exiting the test binary.
		err := flagSet.CommandLine.Set("enum", "type1, type2")
		assert.Nil(t, err)
		assert.Equal(t, []string{"type1", "type2"}, enumSliceData)
	})

	t.Run("Test with invalid value", func(t *testing.T) {
		if os.Getenv("IS_SUB_PROCESS") == "1" {
			flagSet := NewFlagSet()

			flagSet.EnumSliceVar(&enumSliceData, "enum", []EnumVariable{Type1}, "enum",
				AllowdTypes{"type1": Type1, "type2": Type2})
			os.Args = []string{
				os.Args[0],
				"--enum", "type3",
			}
			_ = flagSet.Parse()
			return
		}

		testRun := "-test.run=^TestEnumSliceVar$/^Test_with_invalid_value$"
		cmd := exec.CommandContext(t.Context(), os.Args[0], testRun) //nolint:gosec // re-runs this test binary
		cmd.Env = append(os.Environ(), "IS_SUB_PROCESS=1")

		out, err := cmd.CombinedOutput()
		if e, ok := err.(*exec.ExitError); ok && !e.Success() {
			assert.Contains(t, string(out), `invalid value "type3" for flag -enum`)
			return
		}
		t.Fatalf("process ran with err %v, want exit error", err)
	})
}

func TestEnumSliceVarDefaultsKeepTheirOrder(t *testing.T) {
	allowed := AllowdTypes{"type1": Type1, "type2": Type2, "nil": Nil}

	// The defaults used to be collected by ranging over the allowed types map,
	// so their order changed from one run to the next.
	for range 50 {
		var values []string
		flagData := NewFlagSet().EnumSliceVar(&values, "enum", []EnumVariable{Type2, Type1}, "enum", allowed)

		assert.Equal(t, []string{"type2", "type1"}, values)
		assert.Equal(t, "type2,type1", flagData.defaultValue)
	}
}

func TestEnumSliceVarRepeatedFlagsAccumulateWithDefault(t *testing.T) {
	var values []string
	flagSet := NewFlagSet()
	flagSet.EnumSliceVar(&values, "enum", []EnumVariable{Type1}, "enum", AllowdTypes{"type1": Type1, "type2": Type2})

	assert.NoError(t, flagSet.CommandLine.Set("enum", "type1"))
	assert.NoError(t, flagSet.CommandLine.Set("enum", "type2"))
	assert.Equal(t, []string{"type1", "type2"}, values)
}
