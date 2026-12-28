package goflags

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalizedStringSlice(t *testing.T) {
	expectedABC := []string{"aa", "bb", "cc"}
	expectedFilePath := []string{"/root/home/file0"}

	validTests := map[string][]string{
		"aa,bb,cc":                 expectedABC,
		"  aa, bb,  cc   ":         expectedABC,
		"  `aa`, 'bb',  \"cc\"   ": expectedABC,
		"  `aa`, bb,  \"cc\"   ":   expectedABC,
		"  `aa, bb,  cc\"   ":      expectedABC,
		"  \"aa\", bb,  cc\"   ":   expectedABC,
		"\n  aa, \tbb,  cc\r   ":   expectedABC,

		"\"value1\",value,'value3'": {"value1", "value", "value3"},
		"\"value1\",VALUE,'value3'": {"value1", "value", "value3"},

		"\"/root/home/file0\"":       expectedFilePath,
		"'/root/home/file0'":         expectedFilePath,
		"`/root/home/file0`":         expectedFilePath,
		"\"/root/home/file0\",":      expectedFilePath,
		",\"/root/home/file0\",":     expectedFilePath,
		",\"/root/home/file0\"":      expectedFilePath,
		",,\"/root/home/file0\"":     expectedFilePath,
		"\"\",,\"/root/home/file0\"": expectedFilePath,
		"\" \",\"/root/home/file0\"": expectedFilePath,
		"\"/root/home/file0\",\"\"":  expectedFilePath,
		"/root/home/file0":           expectedFilePath,

		"\"/root/home/file2\",\"/root/home/file3\"":             {"/root/home/file2", "/root/home/file3"},
		"/root/home/file4,/root/home/file5":                     {"/root/home/file4", "/root/home/file5"},
		"\"/root/home/file4,/root/home/file5\"":                 {"/root/home/file4,/root/home/file5"},
		"\"/root/home/file6\",/root/home/file7":                 {"/root/home/file6", "/root/home/file7"},
		"\"c:\\my files\\bug,bounty\"":                          {"c:\\my files\\bug,bounty"},
		"\"c:\\my files\\bug,bounty\",c:\\my_files\\bug bounty": {"c:\\my files\\bug,bounty", "c:\\my_files\\bug bounty"},
	}

	for value, expected := range validTests {
		result, err := ToStringSlice(value, NormalizedStringSliceOptions)
		assert.Nil(t, err)
		assert.Equal(t, result, expected)
	}

	invalidTests := []string{
		"\"/root/home/file0",
		"'/root/home/file0",
		"`/root/home/file0",
		"\"/root/home/file0'",
		"\"/root/home/file0`",
	}

	for _, value := range invalidTests {
		result, err := ToStringSlice(value, NormalizedStringSliceOptions)
		assert.Nil(t, result)
		assert.NotNil(t, err)
	}
}

func TestStringSliceVarRepeatedValuesKeepDefault(t *testing.T) {
	var values StringSlice
	flagSet := NewFlagSet()
	flagSet.StringSliceVar(&values, "list", []string{"80"}, "list", CommaSeparatedStringSliceOptions)

	assert.NoError(t, flagSet.CommandLine.Set("list", "80"))
	assert.NoError(t, flagSet.CommandLine.Set("list", "443"))
	assert.Equal(t, []string{"80", "443"}, []string(values))
}

func TestNormalizedOriginalStringSlice(t *testing.T) {
	result, err := ToStringSlice("/Users/Home/Test/test.yaml", NormalizedOriginalStringSliceOptions)
	assert.Nil(t, err)
	assert.Equal(t, []string{"/Users/Home/Test/test.yaml"}, result, "could not get correct path")

	result, err = ToStringSlice("'test user'", NormalizedOriginalStringSliceOptions)
	assert.Nil(t, err)
	assert.Equal(t, []string{"test user"}, result, "could not get correct path")
}

func TestFileNormalizedStringSliceOptions(t *testing.T) {
	result, err := ToStringSlice("/Users/Home/Test/test.yaml", FileNormalizedStringSliceOptions)
	assert.Nil(t, err)
	assert.Equal(t, []string{"/users/home/test/test.yaml"}, result, "could not get correct path")

	result, err = ToStringSlice("'Test User'", FileNormalizedStringSliceOptions)
	assert.Nil(t, err)
	assert.Equal(t, []string{"test user"}, result, "could not get correct path")
}

func TestFileStringSliceOptions(t *testing.T) {
	filename := "test.txt"
	_ = os.WriteFile(filename, []byte("# this is a comment\nvalue1,value2\nvalue3"), 0644)

	t.Cleanup(func() { assert.NoError(t, os.RemoveAll(filename)) })

	result, err := ToStringSlice(filename, FileStringSliceOptions)
	assert.Nil(t, err)
	assert.Equal(t, []string{"value1,value2", "value3"}, result, "could not get correct path")

	// command line input value
	result, err = ToStringSlice("string:\"contains, comma and quotes.\"", FileStringSliceOptions)
	assert.Nil(t, err)
	assert.Equal(t, []string{"string:\"contains, comma and quotes.\""}, result, "could not get correct path")
}

func TestFileNormalizedOriginalStringSliceOptions(t *testing.T) {
	result, err := ToStringSlice("/Users/Home/Test/test.yaml", FileNormalizedOriginalStringSliceOptions)
	assert.Nil(t, err)
	assert.Equal(t, []string{"/Users/Home/Test/test.yaml"}, result, "could not get correct path")

	result, err = ToStringSlice("'Test User'", FileNormalizedOriginalStringSliceOptions)
	assert.Nil(t, err)
	assert.Equal(t, []string{"Test User"}, result, "could not get correct path")
}

func TestEscapedComma(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		options  Options
		expected []string
	}{
		{
			name:     "escaped comma preserves value",
			input:    `--window-size=1280\,800`,
			options:  CommaSeparatedStringSliceOptions,
			expected: []string{"--window-size=1280,800"},
		},
		{
			name:     "mixed escaped and regular commas",
			input:    `a\,b,c\,d`,
			options:  CommaSeparatedStringSliceOptions,
			expected: []string{"a,b", "c,d"},
		},
		{
			name:     "backslash without comma preserved",
			input:    `path\to\file,other`,
			options:  CommaSeparatedStringSliceOptions,
			expected: []string{`path\to\file`, "other"},
		},
		{
			name:     "multiple options with escaped comma",
			input:    `--window-size=1280\,800,--headless,--disable-gpu`,
			options:  CommaSeparatedStringSliceOptions,
			expected: []string{"--window-size=1280,800", "--headless", "--disable-gpu"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result, err := ToStringSlice(tc.input, tc.options)
			assert.Nil(t, err)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestUnicodeStringSlice(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "single non-ASCII value",
			input:    `C:\templates\nuclei-template-反射xss漏洞.yaml`,
			expected: []string{`C:\templates\nuclei-template-反射xss漏洞.yaml`},
		},
		{
			name:     "comma-separated non-ASCII values",
			input:    `模板.yaml,漏洞.yaml`,
			expected: []string{`模板.yaml`, `漏洞.yaml`},
		},
		{
			name:     "quoted commas with non-ASCII text",
			input:    `"模板,反射.yaml","漏洞,存储.yaml"`,
			expected: []string{`模板,反射.yaml`, `漏洞,存储.yaml`},
		},
		{
			name:     "escaped commas with non-ASCII text",
			input:    `模板\,反射.yaml,漏洞\,存储.yaml`,
			expected: []string{`模板,反射.yaml`, `漏洞,存储.yaml`},
		},
		{
			name:     "literal percent characters",
			input:    `模板-%s-100%.yaml`,
			expected: []string{`模板-%s-100%.yaml`},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result, err := ToStringSlice(tc.input, CommaSeparatedStringSliceOptions)
			assert.NoError(t, err)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestToStringSliceWithoutIsEmpty(t *testing.T) {
	t.Run("normalize only", func(t *testing.T) {
		result, err := ToStringSlice("a, b", Options{Normalize: strings.TrimSpace})
		assert.Nil(t, err)
		assert.Equal(t, []string{"a", "b"}, result)
	})

	t.Run("from file only", func(t *testing.T) {
		file, err := os.CreateTemp(t.TempDir(), "items")
		assert.Nil(t, err)
		_, err = file.WriteString("one\ntwo\n")
		assert.Nil(t, err)
		assert.Nil(t, file.Close())

		result, err := ToStringSlice(file.Name(), Options{IsFromFile: isFromFile})
		assert.Nil(t, err)
		assert.Equal(t, []string{"one", "two"}, result)
	})

	t.Run("flag with custom options", func(t *testing.T) {
		var values StringSlice
		flagSet := NewFlagSet()
		flagSet.StringSliceVarP(&values, "item", "i", []string{"x"}, "items", Options{Normalize: strings.TrimSpace})
		assert.Nil(t, flagSet.CommandLine.Set("item", " y "))
		assert.Equal(t, StringSlice{"y"}, values)
	})
}

func TestQuotedItemAfterSpace(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		options  Options
		expected []string
	}{
		{
			name:     "comma separated",
			input:    `a, "b,c"`,
			options:  CommaSeparatedStringSliceOptions,
			expected: []string{"a", "b,c"},
		},
		{
			name:     "spaces on both sides of the comma",
			input:    `"a,b" , 'c,d'`,
			options:  CommaSeparatedStringSliceOptions,
			expected: []string{"a,b", "c,d"},
		},
		{
			name:     "normalized",
			input:    "A,\t`B,C`",
			options:  NormalizedStringSliceOptions,
			expected: []string{"a", "b,c"},
		},
		{
			name:     "unclosed quote after a space stays plain text",
			input:    `a, "b,c`,
			options:  CommaSeparatedStringSliceOptions,
			expected: []string{"a", ` "b`, "c"},
		},
		{
			name:     "apostrophe in a later item does not close the quote",
			input:    `a, 'x, it's`,
			options:  CommaSeparatedStringSliceOptions,
			expected: []string{"a", " 'x", " it's"},
		},
		{
			name:     "apostrophe in a later item does not close the quote, normalized",
			input:    `a, 'x, it's`,
			options:  NormalizedStringSliceOptions,
			expected: []string{"a", "x", "it's"},
		},
		{
			name:     "spaces after the closing quote",
			input:    `a, "b,c"  , d`,
			options:  CommaSeparatedStringSliceOptions,
			expected: []string{"a", "b,c", " d"},
		},
		{
			name:     "spaces inside the quotes are kept",
			input:    `a, " b,c "`,
			options:  CommaSeparatedStringSliceOptions,
			expected: []string{"a", " b,c "},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result, err := ToStringSlice(tc.input, tc.options)
			assert.NoError(t, err)
			assert.Equal(t, tc.expected, result)
		})
	}

	t.Run("flag", func(t *testing.T) {
		var values StringSlice
		flagSet := NewFlagSet()
		flagSet.StringSliceVarP(&values, "template", "t", nil, "templates", CommaSeparatedStringSliceOptions)
		assert.NoError(t, flagSet.CommandLine.Set("template", `a.yaml, "my,templates/b.yaml"`))
		assert.Equal(t, StringSlice{"a.yaml", "my,templates/b.yaml"}, values)
	})
}
