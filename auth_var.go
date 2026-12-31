package goflags

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"
)

// AuthVar handles authentication tokens with support for:
// - Direct value: -auth TOKEN
// - Interactive prompt: -auth (prompts for masked input)
// - Environment variable fallback
type AuthVar struct {
	field  *string
	envKey string
	// initial is the value when the flag was registered, after loading the
	// environment. It tells a value set by the caller apart from that
	// starting value, since String must not return the token.
	initial string
}

func (a *AuthVar) Set(value string) error {
	if isBoolLikeValue(value) {
		token, err := promptForToken()
		if err != nil {
			return err
		}
		*a.field = token
	} else {
		*a.field = value
	}

	if a.envKey != "" && *a.field != "" {
		// Ignore the error: the flag package reports a failed Set with the
		// raw value, which here is the token.
		_ = os.Setenv(a.envKey, *a.field)
	}
	return nil
}

func (a *AuthVar) IsBoolFlag() bool {
	return true
}

// String returns an empty string. The flag package records String as the
// default value when the flag is registered and prints it in the help, so
// returning the token here would print a token loaded from the environment.
func (a *AuthVar) String() string {
	return ""
}

func isBoolLikeValue(value string) bool {
	switch value {
	case "true", "TRUE", "True", "t", "T", "1":
		return true
	}
	return false
}

func promptForToken() (string, error) {
	fmt.Print("Enter authentication token: ")
	token, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return "", fmt.Errorf("failed to read token: %w", err)
	}
	return string(token), nil
}

func (flagSet *FlagSet) AuthVar(field *string, long, envKey, usage string) *FlagData {
	return flagSet.AuthVarP(field, long, "", envKey, usage)
}

func (flagSet *FlagSet) AuthVarP(field *string, long, short, envKey, usage string) *FlagData {
	if field == nil {
		panic(fmt.Errorf("field cannot be nil for flag -%v", long))
	}

	// Environment variable names can't contain = or NUL. Set ignores the
	// os.Setenv error, so reject such a name here instead.
	if strings.ContainsAny(envKey, "=\x00") {
		panic(fmt.Sprintf("invalid environment variable name %q for flag -%v", envKey, long))
	}

	if envKey != "" {
		if envValue := os.Getenv(envKey); envValue != "" {
			*field = envValue
		}
	}

	authVar := &AuthVar{
		field:   field,
		envKey:  envKey,
		initial: *field,
	}

	flagData := &FlagData{
		usage:        usage,
		long:         long,
		defaultValue: "",
	}

	if short != "" {
		flagData.short = short
		flagSet.CommandLine.Var(authVar, short, usage)
		flagSet.flagKeys.Set(short, flagData)
	}
	flagSet.CommandLine.Var(authVar, long, usage)
	flagSet.flagKeys.Set(long, flagData)
	return flagData
}
