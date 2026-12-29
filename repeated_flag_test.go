package goflags

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// sequences returns every sequence of one to maxLen of the values.
func sequences(values []string, maxLen int) [][]string {
	var all [][]string
	last := [][]string{nil}
	for range maxLen {
		var next [][]string
		for _, sequence := range last {
			for _, value := range values {
				next = append(next, append(slices.Clone(sequence), value))
			}
		}
		all = append(all, next...)
		last = next
	}
	return all
}

// A repeated list flag keeps the values of every use, whatever the default is,
// and one use with all the values gives the same result.
func TestRepeatedListFlagKeepsEveryValue(t *testing.T) {
	values := []string{"80", "443", "8443"}
	allowed := AllowdTypes{"80": 0, "443": 1, "8443": 2}
	defaults := [][]string{{"80"}, {"80", "443"}, {"443", "80"}, {"80", "443", "8443"}}

	for _, defaultValues := range defaults {
		for _, given := range sequences(values, 4) {
			for _, repeated := range []bool{true, false} {
				var list StringSlice
				var enums []string
				var ports Port
				var enumDefaults []EnumVariable
				for _, value := range defaultValues {
					enumDefaults = append(enumDefaults, allowed[value])
				}

				flagSet := NewFlagSet()
				flagSet.StringSliceVarP(&list, "list", "l", defaultValues, "list", CommaSeparatedStringSliceOptions)
				flagSet.EnumSliceVarP(&enums, "enum", "e", enumDefaults, "enum", allowed)
				flagSet.PortVarP(&ports, "port", "p", defaultValues, "port")

				var args []string
				if repeated {
					for i, value := range given {
						// alternate between the short and the long name
						names := [][]string{{"-l", "-e", "-p"}, {"-list", "-enum", "-port"}}[i%2]
						args = append(args, names[0], value, names[1], value, names[2], value)
					}
				} else {
					joined := strings.Join(given, ",")
					args = []string{"-l", joined, "-e", joined, "-p", joined}
				}
				require.NoError(t, flagSet.CommandLine.Parse(args))

				var wantPorts []int
				for _, value := range given {
					port, err := strconv.Atoi(value)
					require.NoError(t, err)
					wantPorts = append(wantPorts, port)
				}
				slices.Sort(wantPorts)
				wantPorts = slices.Compact(wantPorts)

				require.Equal(t, given, []string(list), "StringSlice, default %v, args %v", defaultValues, args)
				require.Equal(t, given, enums, "EnumSlice, default %v, args %v", defaultValues, args)
				require.Equal(t, wantPorts, ports.AsPorts(), "Port, default %v, args %v", defaultValues, args)
			}
		}
	}
}

// The same holds for a list in the config file that starts with the default.
func TestConfigListKeepsDefaultValue(t *testing.T) {
	var list StringSlice
	var enums []string
	var ports Port
	flagSet := NewFlagSet()
	flagSet.StringSliceVar(&list, "list", []string{"80"}, "list", CommaSeparatedStringSliceOptions)
	flagSet.EnumSliceVar(&enums, "enum", []EnumVariable{0}, "enum", AllowdTypes{"80": 0, "443": 1})
	flagSet.PortVar(&ports, "port", []string{"80"}, "port")

	config := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(config, []byte("list: ['80', '443']\nenum: ['80', '443']\nport: ['80', '443']\n"), 0o600))
	require.NoError(t, flagSet.MergeConfigFile(config))

	require.Equal(t, []string{"80", "443"}, []string(list))
	require.Equal(t, []string{"80", "443"}, enums)
	require.Equal(t, []int{80, 443}, ports.AsPorts())
}

// Flags parsed after a config file replace the enum values of the file.
func TestEnumFlagReplacesEarlierConfig(t *testing.T) {
	var enums []string
	flagSet := NewFlagSet()
	flagSet.EnumSliceVarP(&enums, "enum", "e", []EnumVariable{0}, "enum", AllowdTypes{"80": 0, "443": 1, "8443": 2})

	config := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(config, []byte("enum: ['80', '443']\n"), 0o600))
	require.NoError(t, flagSet.MergeConfigFile(config))
	require.Equal(t, []string{"80", "443"}, enums)

	require.NoError(t, flagSet.CommandLine.Parse([]string{"-e", "8443", "-enum", "80"}))
	require.Equal(t, []string{"8443", "80"}, enums)
}

// After a config file that can't be loaded, the first flag still replaces the default.
func TestFailedConfigKeepsDefaultReplaceable(t *testing.T) {
	var list StringSlice
	var ports Port
	var enums []string
	flagSet := NewFlagSet()
	flagSet.StringSliceVar(&list, "list", []string{"80"}, "list", CommaSeparatedStringSliceOptions)
	flagSet.PortVar(&ports, "port", []string{"80"}, "port")
	flagSet.EnumSliceVar(&enums, "enum", []EnumVariable{0}, "enum", AllowdTypes{"80": 0, "443": 1})
	flagSet.EnumSliceVar(&[]string{}, "invalid", []EnumVariable{0}, "invalid", AllowdTypes{"80": 0})

	config := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(config, []byte("list: ['443']\nport: ['443']\nenum: ['443']\ninvalid: ['1']\n"), 0o600))
	require.Error(t, flagSet.MergeConfigFile(config))
	require.Equal(t, []string{"80"}, []string(list))
	require.Equal(t, []int{80}, ports.AsPorts())
	require.Equal(t, []string{"80"}, enums)

	require.NoError(t, flagSet.CommandLine.Parse([]string{"-list", "443", "-port", "443", "-enum", "443"}))
	require.Equal(t, []string{"443"}, []string(list))
	require.Equal(t, []int{443}, ports.AsPorts())
	require.Equal(t, []string{"443"}, enums)
}

// The same after a default that code gave through Value.Set, which the config
// file may replace, unlike a flag from the command line. It comes back when the
// file can't be loaded, and the next value is added to it.
func TestFailedConfigKeepsGivenDefault(t *testing.T) {
	var list StringSlice
	var ports Port
	var enums []string
	flagSet := NewFlagSet()
	flagSet.StringSliceVar(&list, "list", []string{"80"}, "list", CommaSeparatedStringSliceOptions)
	flagSet.PortVar(&ports, "port", []string{"80"}, "port")
	flagSet.EnumSliceVar(&enums, "enum", []EnumVariable{0}, "enum", AllowdTypes{"80": 0, "443": 1})
	flagSet.EnumSliceVar(&[]string{}, "invalid", []EnumVariable{0}, "invalid", AllowdTypes{"80": 0})

	set := func(value string) {
		for _, name := range []string{"list", "port", "enum"} {
			require.NoError(t, flagSet.CommandLine.Lookup(name).Value.Set(value))
		}
	}
	set("80")

	config := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(config, []byte("list: ['443']\nport: ['443']\nenum: ['443']\ninvalid: ['1']\n"), 0o600))
	require.Error(t, flagSet.MergeConfigFile(config))

	set("443")
	require.Equal(t, []string{"80", "443"}, []string(list))
	require.Equal(t, []int{80, 443}, ports.AsPorts())
	require.Equal(t, []string{"80", "443"}, enums)
}
