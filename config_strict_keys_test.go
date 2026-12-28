package goflags

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func strictKeysFlagSet(t *testing.T) (*FlagSet, *string, *string) {
	t.Helper()

	var ports, rate string
	flagSet := NewFlagSet()
	flagSet.StringVarP(&ports, "port", "p", "", "ports to scan")
	flagSet.StringVar(&rate, "rate", "", "packets per second")
	flagSet.CallbackVar(func() {}, "update", "update templates")
	return flagSet, &ports, &rate
}

func writeStrictConfig(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

// A key the flag set does not know used to be dropped without a word, so the
// option stayed at its default while the run looked configured.
func TestMergeConfigFileRefusesAKeyNoFlagTakes(t *testing.T) {
	flagSet, ports, _ := strictKeysFlagSet(t)
	path := writeStrictConfig(t, "port: \"8005\"\nratee: 5\n")

	err := flagSet.MergeConfigFile(path)
	require.Error(t, err)
	require.Contains(t, err.Error(), "ratee")
	require.Contains(t, err.Error(), `did you mean "rate"`, "a typo has to point at the option that was meant")
	require.Empty(t, *ports, "a refused file is not applied")
}

// A key naming a callback flag stays accepted and ignored, as it was before:
// goflags registers those flags and leaves them out of config files on purpose.
func TestMergeConfigFileKeepsIgnoringAConfigSkippedFlag(t *testing.T) {
	flagSet, ports, _ := strictKeysFlagSet(t)
	path := writeStrictConfig(t, "port: \"8005\"\nupdate: true\n")

	require.NoError(t, flagSet.MergeConfigFile(path))
	require.Equal(t, "8005", *ports)
}

// The keys a flag set knows still merge, and a file with none of them is fine.
func TestMergeConfigFileAppliesKnownKeys(t *testing.T) {
	flagSet, ports, rate := strictKeysFlagSet(t)
	path := writeStrictConfig(t, "port: \"8005\"\nrate: 150\n")

	require.NoError(t, flagSet.MergeConfigFile(path))
	require.Equal(t, "8005", *ports)
	require.Equal(t, "150", *rate)

	empty := writeStrictConfig(t, "# nothing set here\n")
	require.NoError(t, flagSet.MergeConfigFile(empty))
}
