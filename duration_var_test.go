package goflags

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDurationVar(t *testing.T) {
	t.Run("day-unit", func(t *testing.T) {
		var tt time.Duration
		flagSet := NewFlagSet()
		flagSet.CreateGroup("Config", "Config",
			flagSet.DurationVarP(&tt, "time-out", "tm", 0, "timeout for the process"),
		)
		os.Args = []string{
			os.Args[0],
			"-time-out", "2d",
		}
		err := flagSet.Parse()
		assert.Nil(t, err)
		assert.Equal(t, 2*24*time.Hour, tt)
		tearDown(t.Name())
	})

	t.Run("without-unit", func(t *testing.T) {
		var tt time.Duration
		flagSet := NewFlagSet()
		flagSet.CreateGroup("Config", "Config",
			flagSet.DurationVarP(&tt, "time-out", "tm", 0, "timeout for the process"),
		)
		os.Args = []string{
			os.Args[0],
			"-time-out", "2",
		}
		err := flagSet.Parse()
		assert.Nil(t, err)
		assert.Equal(t, 2*time.Second, tt)
		tearDown(t.Name())
	})
}

func TestDurationValueSetInvalidKeepsValue(t *testing.T) {
	tt := 7 * time.Second
	d := (*durationValue)(&tt)

	err := d.Set("abc")
	require.Error(t, err)
	require.Contains(t, err.Error(), "abc", "error should say why the value was rejected")
	require.Equal(t, 7*time.Second, tt, "a rejected value must not change the field")

	require.NoError(t, d.Set("2m"))
	require.Equal(t, 2*time.Minute, tt)
}
