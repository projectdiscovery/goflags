package goflags

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAuthVarWithValue(t *testing.T) {
	const envKey = "TEST_AUTH_KEY"

	t.Setenv(envKey, "")

	var authValue string
	flagSet := NewFlagSet()
	flagSet.AuthVarP(&authValue, "auth", "a", envKey, "authentication token")

	err := flagSet.Parse("-auth=my-secret-token")
	assert.Nil(t, err)
	assert.Equal(t, "my-secret-token", authValue)
	assert.Equal(t, "my-secret-token", os.Getenv(envKey))
}

func TestAuthVarWithShortFlag(t *testing.T) {
	const envKey = "TEST_AUTH_KEY_SHORT"

	t.Setenv(envKey, "")

	var authValue string
	flagSet := NewFlagSet()
	flagSet.AuthVarP(&authValue, "auth", "a", envKey, "authentication token")

	err := flagSet.Parse("-a=short-token")
	assert.Nil(t, err)
	assert.Equal(t, "short-token", authValue)
	assert.Equal(t, "short-token", os.Getenv(envKey))
}

func TestAuthVarFromExistingEnv(t *testing.T) {
	const envKey = "TEST_AUTH_KEY_ENV"

	t.Setenv(envKey, "env-token")

	var authValue string
	flagSet := NewFlagSet()
	flagSet.AuthVarP(&authValue, "auth", "a", envKey, "authentication token")

	err := flagSet.Parse("")
	assert.Nil(t, err)
	assert.Equal(t, "env-token", authValue)
}

func TestAuthVarFlagOverridesEnv(t *testing.T) {
	const envKey = "TEST_AUTH_KEY_OVERRIDE"

	t.Setenv(envKey, "env-token")

	var authValue string
	flagSet := NewFlagSet()
	flagSet.AuthVarP(&authValue, "auth", "a", envKey, "authentication token")

	err := flagSet.Parse("-auth=flag-token")
	assert.Nil(t, err)
	assert.Equal(t, "flag-token", authValue)
	assert.Equal(t, "flag-token", os.Getenv(envKey))
}

func TestAuthVarRejectsInvalidEnvKey(t *testing.T) {
	t.Parallel()

	for _, envKey := range []string{"MY=TOKEN", "MY\x00TOKEN"} {
		var authValue string

		want := fmt.Sprintf("invalid environment variable name %q for flag -auth", envKey)
		assert.PanicsWithValue(t, want, func() {
			NewFlagSet().AuthVar(&authValue, "auth", envKey, "authentication token")
		})
	}

	var authValue string

	assert.NotPanics(t, func() {
		NewFlagSet().AuthVar(&authValue, "auth", "", "authentication token")
	}, "an empty env key means no environment variable")
}

// A token loaded from the environment must not show up in the flag help.
// The flag package prints the value String returned at registration as the
// default, so String must not return the token.
func TestAuthVarTokenNotInFlagDefaults(t *testing.T) {
	const envKey = "TEST_AUTH_KEY_HELP"
	t.Setenv(envKey, "env-token")

	var authValue string
	flagSet := NewFlagSet()
	flagSet.AuthVarP(&authValue, "auth", "a", envKey, "authentication token")

	var buf bytes.Buffer
	flagSet.CommandLine.SetOutput(&buf)
	flagSet.CommandLine.PrintDefaults()
	assert.NotContains(t, buf.String(), "env-token")
	assert.Equal(t, "env-token", authValue)
}

// Masking String must not change config precedence: a token given on the
// command line still wins over the config file, and a token from the
// environment is still replaced by the config file, as before.
func TestAuthVarConfigPrecedence(t *testing.T) {
	const envKey = "TEST_AUTH_KEY_CONFIG"
	t.Setenv(envKey, "env-token")
	configFile := filepath.Join(t.TempDir(), "config.yaml")
	writeTestConfig(t, configFile, "auth: config-token\n")

	var fromEnv string
	envFlagSet := NewFlagSet()
	envFlagSet.AuthVar(&fromEnv, "auth", envKey, "authentication token")
	assert.NoError(t, envFlagSet.MergeConfigFile(configFile))
	assert.Equal(t, "config-token", fromEnv)

	var fromFlag string
	flagFlagSet := NewFlagSet()
	flagFlagSet.AuthVar(&fromFlag, "auth", envKey, "authentication token")
	assert.NoError(t, flagFlagSet.Parse("-auth=flag-token"))
	assert.NoError(t, flagFlagSet.MergeConfigFile(configFile))
	assert.Equal(t, "flag-token", fromFlag)

	var fromCode string
	codeFlagSet := NewFlagSet()
	codeFlagSet.AuthVar(&fromCode, "auth", envKey, "authentication token")
	fromCode = "code-token"
	assert.NoError(t, codeFlagSet.MergeConfigFile(configFile))
	assert.Equal(t, "code-token", fromCode)
}
