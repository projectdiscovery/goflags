package goflags

import (
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAuthVarWithValue(t *testing.T) {
	const envKey = "TEST_AUTH_KEY"
	os.Unsetenv(envKey)
	defer os.Unsetenv(envKey)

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
	os.Unsetenv(envKey)
	defer os.Unsetenv(envKey)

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
	os.Setenv(envKey, "env-token")
	defer os.Unsetenv(envKey)

	var authValue string
	flagSet := NewFlagSet()
	flagSet.AuthVarP(&authValue, "auth", "a", envKey, "authentication token")

	err := flagSet.Parse("")
	assert.Nil(t, err)
	assert.Equal(t, "env-token", authValue)
}

func TestAuthVarFlagOverridesEnv(t *testing.T) {
	const envKey = "TEST_AUTH_KEY_OVERRIDE"
	os.Setenv(envKey, "env-token")
	defer os.Unsetenv(envKey)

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
