package goflags

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPortType(t *testing.T) {
	port := &Port{}
	_ = port.Set("21-25,80,TCP:443")
	require.ElementsMatch(t, port.AsPorts(), []int{21, 22, 23, 24, 25, 80, 443}, "could not get correct ports")

	t.Run("comma-separated", func(t *testing.T) {
		port := &Port{}
		_ = port.Set("80,443")
		require.ElementsMatch(t, port.AsPorts(), []int{80, 443}, "could not get correct ports")
	})
	t.Run("dash", func(t *testing.T) {
		port := &Port{}
		_ = port.Set("21-25")
		require.ElementsMatch(t, port.AsPorts(), []int{21, 22, 23, 24, 25}, "could not get correct ports")
	})
	t.Run("dash-suffix", func(t *testing.T) {
		port := &Port{}
		_ = port.Set("1-")
		require.Len(t, port.AsPorts(), 65535, "could not get correct ports")
	})
	t.Run("full", func(t *testing.T) {
		port := &Port{}
		_ = port.Set("full")
		require.Len(t, port.AsPorts(), 65535, "could not get correct ports")

		port = &Port{}
		_ = port.Set("*")
		require.Len(t, port.AsPorts(), 65535, "could not get correct ports")
	})
	t.Run("top-xxx", func(t *testing.T) {
		port := &Port{}
		_ = port.Set("top-100")
		require.Len(t, port.AsPorts(), 100, "could not get correct ports")

		port = &Port{}
		_ = port.Set("top-1000")
		require.Len(t, port.AsPorts(), 1000, "could not get correct ports")
	})
	t.Run("services", func(t *testing.T) {
		port := &Port{}
		_ = port.Set("http,ftp")
		require.ElementsMatch(t, port.AsPorts(), []int{80, 8008, 21}, "could not get correct ports")
	})
	t.Run("services-wildcard", func(t *testing.T) {
		port := &Port{}
		_ = port.Set("ftp*")
		require.ElementsMatch(t, port.AsPorts(), []int{21, 20, 989, 990, 574, 8021}, "could not get correct ports")
	})
	t.Run("colon", func(t *testing.T) {
		port := &Port{}
		_ = port.Set("TCP:443,UDP:53")
		require.ElementsMatch(t, port.AsPorts(), []int{443, 53}, "could not get correct ports")
	})
}

func TestPortSetIgnoresOutOfRangePorts(t *testing.T) {
	t.Run("single", func(t *testing.T) {
		port := &Port{}
		_ = port.Set("80,65536,70000")
		require.ElementsMatch(t, port.AsPorts(), []int{80}, "could not get correct ports")
	})
	t.Run("colon", func(t *testing.T) {
		port := &Port{}
		_ = port.Set("TCP:443,TCP:70000,UDP:0")
		require.ElementsMatch(t, port.AsPorts(), []int{443}, "could not get correct ports")
	})
	t.Run("range starting at zero", func(t *testing.T) {
		port := &Port{}
		_ = port.Set("0-3")
		require.ElementsMatch(t, port.AsPorts(), []int{1, 2, 3}, "could not get correct ports")
	})
	t.Run("range past 65535", func(t *testing.T) {
		port := &Port{}
		_ = port.Set("65533-65540")
		require.ElementsMatch(t, port.AsPorts(), []int{65533, 65534, 65535}, "could not get correct ports")
	})
	t.Run("range far past 65535", func(t *testing.T) {
		port := &Port{}
		_ = port.Set("1-655350")
		require.Len(t, port.AsPorts(), 65535, "could not get correct ports")
	})
	t.Run("range outside 1-65535", func(t *testing.T) {
		port := &Port{}
		_ = port.Set("70000-70010")
		require.Empty(t, port.AsPorts(), "could not get correct ports")
	})
}

func TestPortSetMixedKeywordLists(t *testing.T) {
	t.Run("top-100,31337", func(t *testing.T) {
		keywordOnly := &Port{}
		_ = keywordOnly.Set("top-100")
		require.NotContains(t, keywordOnly.AsPorts(), 31337, "31337 must be outside top-100")
		require.Contains(t, keywordOnly.AsPorts(), 80)

		port := &Port{}
		_ = port.Set("top-100,31337")
		require.Len(t, port.AsPorts(), 101, "could not get correct ports")
		require.Contains(t, port.AsPorts(), 31337)
		require.Contains(t, port.AsPorts(), 80)
	})
	t.Run("80,full", func(t *testing.T) {
		port := &Port{}
		_ = port.Set("80,full")
		require.Len(t, port.AsPorts(), 65535, "could not get correct ports")
		require.Contains(t, port.AsPorts(), 80)
	})
	t.Run("22,*", func(t *testing.T) {
		port := &Port{}
		_ = port.Set("22,*")
		require.Len(t, port.AsPorts(), 65535, "could not get correct ports")
		require.Contains(t, port.AsPorts(), 22)
	})
	t.Run("80,-", func(t *testing.T) {
		port := &Port{}
		_ = port.Set("80,-")
		require.Len(t, port.AsPorts(), 65535, "could not get correct ports")
		require.Contains(t, port.AsPorts(), 80)
	})
	t.Run("top-1000,54321", func(t *testing.T) {
		keywordOnly := &Port{}
		_ = keywordOnly.Set("top-1000")
		require.NotContains(t, keywordOnly.AsPorts(), 54321, "54321 must be outside top-1000")

		port := &Port{}
		_ = port.Set("top-1000,54321")
		require.Len(t, port.AsPorts(), 1001, "could not get correct ports")
		require.Contains(t, port.AsPorts(), 54321)
	})
}

func TestPortSetListWithSpaces(t *testing.T) {
	t.Run("numbers", func(t *testing.T) {
		port := &Port{}
		_ = port.Set("80, 443 , 8080")
		require.ElementsMatch(t, port.AsPorts(), []int{80, 443, 8080}, "could not get correct ports")
	})
	t.Run("services and colon", func(t *testing.T) {
		port := &Port{}
		_ = port.Set("ftp, TCP:443")
		require.ElementsMatch(t, port.AsPorts(), []int{21, 443}, "could not get correct ports")
	})
	t.Run("range and keyword", func(t *testing.T) {
		port := &Port{}
		_ = port.Set(" top-100, 21-25 ")
		require.Len(t, port.AsPorts(), 101, "could not get correct ports")
		require.Contains(t, port.AsPorts(), 24)
	})
}

func TestPortListWithSpacesViaFlagSet(t *testing.T) {
	flagSet := NewFlagSet()
	var p Port
	flagSet.PortVarP(&p, "ports", "p", nil, "ports to scan")

	os.Args = []string{
		os.Args[0],
		"-p", "80, 443",
	}
	err := flagSet.Parse()
	require.Nil(t, err)
	require.ElementsMatch(t, p.AsPorts(), []int{80, 443}, "could not get correct ports")
}

func TestPortKeywordInListViaFlagSet(t *testing.T) {
	flagSet := NewFlagSet()
	var p Port
	flagSet.PortVarP(&p, "ports", "p", nil, "ports to scan")

	os.Args = []string{
		os.Args[0],
		"-p", "top-100,31337",
	}
	err := flagSet.Parse()
	require.Nil(t, err)
	require.Len(t, p.AsPorts(), 101, "could not get correct ports")
	require.Contains(t, p.AsPorts(), 31337)
}

func BenchmarkPortStringFull(b *testing.B) {
	port := &Port{}
	require.NoError(b, port.Set("full"))

	for b.Loop() {
		if result := port.String(); len(result) == 0 {
			b.Fatal("Port.String returned an empty result")
		}
	}
}

func TestAsPortsIsSorted(t *testing.T) {
	var port Port
	require.NoError(t, port.Set("8080,443,22-25,80,21"))
	for i := 0; i < 20; i++ {
		require.Equal(t, []int{21, 22, 23, 24, 25, 80, 443, 8080}, port.AsPorts())
	}
}

func TestPortServiceNameCaseInsensitive(t *testing.T) {
	tests := []struct {
		value string
		want  []int
	}{
		{"http", []int{80, 8008}},
		{"HTTP", []int{80, 8008}},
		{"Http", []int{80, 8008}},
		{"3COM-NSD", []int{1742}},
		{"HTTP*", []int{80, 280, 443, 591, 593, 4180, 8000, 8008, 8080, 8443, 8990, 8991}},
		{"X11", []int{6000}},
		{"x11", []int{6010, 6011, 6012, 6013, 6014, 6015, 6016, 6017, 6018, 6019, 6020, 6021, 6022, 6023, 6024, 6025, 6026, 6027, 6028, 6029, 6030, 6031, 6032, 6033, 6034, 6035, 6036, 6037, 6038, 6039, 6040, 6041, 6042, 6043, 6044, 6045, 6046, 6047, 6048, 6049, 6050, 6051, 6052, 6053, 6054, 6055, 6056, 6057, 6058, 6060, 6061, 6062, 6063}},
		{"X11*", []int{6000, 6001, 6002, 6003, 6004, 6005, 6006, 6007, 6008, 6009, 6059}},
		{"x11*", []int{6010, 6011, 6012, 6013, 6014, 6015, 6016, 6017, 6018, 6019, 6020, 6021, 6022, 6023, 6024, 6025, 6026, 6027, 6028, 6029, 6030, 6031, 6032, 6033, 6034, 6035, 6036, 6037, 6038, 6039, 6040, 6041, 6042, 6043, 6044, 6045, 6046, 6047, 6048, 6049, 6050, 6051, 6052, 6053, 6054, 6055, 6056, 6057, 6058, 6060, 6061, 6062, 6063}},
	}
	for _, tc := range tests {
		t.Run(tc.value, func(t *testing.T) {
			var port Port
			require.NoError(t, port.Set(tc.value))
			require.Equal(t, tc.want, port.AsPorts())
		})
	}
}
