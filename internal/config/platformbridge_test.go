package config_test

import (
	"strings"
	"testing"

	"github.com/TheScottBot/the-front-buttons/internal/config"
)

// withBridge is a valid file with a platform_bridge line before its pages.
func withBridge(value string) string {
	return strings.Replace(validConfiguration, "pages:\n", "platform_bridge: "+value+"\npages:\n", 1)
}

// TestDecode_AcceptsThePuregoPlatformBridge: a file may still say
// platform_bridge: purego, which changes nothing, and a file without it decodes
// with none, so saving never writes one in.
func TestDecode_AcceptsThePuregoPlatformBridge(t *testing.T) {
	t.Parallel()

	configuration, decodeError := newTestDecoder(t).Decode([]byte(withBridge("purego")))
	if decodeError != nil || configuration.PlatformBridge != config.PlatformBridgePurego {
		t.Errorf("want purego accepted, got %q (%v)", configuration.PlatformBridge, decodeError)
	}

	if bare := decodeValidConfiguration(t); bare.PlatformBridge != "" {
		t.Errorf("want no bridge decoded from a file without one, got %q", bare.PlatformBridge)
	}
}

// TestDecode_RefusesAnUnknownPlatformBridge: any value but purego,
// the removed cgo included, refuses the whole file, naming the field, with the
// line it is on.
func TestDecode_RefusesAnUnknownPlatformBridge(t *testing.T) {
	t.Parallel()

	for name, check := range map[string]struct {
		value  string
		reason config.Reason
	}{
		"the removed cgo":  {"cgo", config.ReasonUnknownBridge},
		"another bridge":   {"swift", config.ReasonUnknownBridge},
		"capitals":         {"Purego", config.ReasonUnknownBridge},
		"padded":           {`" purego"`, config.ReasonUnknownBridge},
		"empty text":       {`""`, config.ReasonUnknownBridge},
		"a number":         {"1", config.ReasonWrongType},
		"a list":           {"[purego]", config.ReasonWrongType},
		"nothing after it": {"", config.ReasonWrongType},
	} {
		problem := requireProblem(t, withBridge(check.value), check.reason)
		if problem.Path != "platform_bridge" || problem.Line == 0 || !strings.Contains(problem.Detail, "purego") {
			t.Errorf("%s: want %s at platform_bridge with its line and the value allowed, got %+v",
				name, check.reason, problem)
		}
	}
}

// TestEncode_WritesPlatformBridgeOnlyWhenSet: the bridge round trips through
// the encoder, before the pages, and a file without it is written without it.
func TestEncode_WritesPlatformBridgeOnlyWhenSet(t *testing.T) {
	t.Parallel()

	decoder := newTestDecoder(t)

	for _, check := range []struct {
		file string
		want config.PlatformBridge
	}{
		{withBridge("purego"), config.PlatformBridgePurego},
		{validConfiguration, ""},
	} {
		configuration, decodeError := decoder.Decode([]byte(check.file))
		if decodeError != nil {
			t.Fatal(decodeError)
		}

		encoded, encodeError := decoder.Encode(configuration.Clone())
		if encodeError != nil {
			t.Fatal(encodeError)
		}

		written := string(encoded)
		if strings.Contains(written, "platform_bridge:") != (check.want != "") ||
			strings.Index(written, "platform_bridge:") > strings.Index(written, "pages:") {
			t.Errorf("want the bridge %q written only when set, before the pages, got:\n%s", check.want, written)
		}

		reread, rereadError := decoder.Decode(encoded)
		if rereadError != nil {
			t.Fatal(rereadError)
		}

		if reread.PlatformBridge != check.want {
			t.Errorf("want %q after a round trip, got %q", check.want, reread.PlatformBridge)
		}
	}
}
