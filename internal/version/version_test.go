package version

import (
	"testing"

	testify "github.com/stretchr/testify/require"
)

// Test_ParseVersion_TableDriven covers every branch of parseVersion: the
// happy path, the trailing-whitespace regression guard (Masterminds/semver
// v3 rejects surrounding whitespace, which previously caused the daemon to
// silently log version=0.0.0 when version.txt was written with `echo`),
// surrounding whitespace on both ends, the empty-string fallback, and the
// generic invalid-input fallback.
func Test_ParseVersion_TableDriven(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "happy path", in: "0.1.0", want: "0.1.0"},
		{name: "trailing newline (regression guard for issue #229)", in: "0.1.0\n", want: "0.1.0"},
		{name: "surrounding spaces", in: "  1.2.3  ", want: "1.2.3"},
		{name: "leading and trailing whitespace mix", in: "\t 2.0.0-beta.1 \r\n", want: "2.0.0-beta.1"},
		{name: "empty string falls back to 0.0.0", in: "", want: "0.0.0"},
		{name: "only whitespace falls back to 0.0.0", in: " \n\t ", want: "0.0.0"},
		{name: "non-semver string falls back to 0.0.0", in: "not-a-version", want: "0.0.0"},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert := testify.New(t)

			got := parseVersion(tc.in)
			assert.NotNil(got, "parseVersion must never return nil")
			assert.Equal(tc.want, got.String(), "parsed semver string mismatch for input %q", tc.in)
		})
	}
}

// Test_SemVer_UsesEmbeddedVersion verifies that the public SemVer entry
// point parses the embedded package-level version string rather than
// returning it verbatim or bypassing parseVersion. We override version with
// trailing whitespace and assert that SemVer trims and parses it correctly.
func Test_SemVer_UsesEmbeddedVersion(t *testing.T) {
	assert := testify.New(t)

	originalVersion := version
	version = "1.2.3 \n"
	defer func() {
		version = originalVersion
	}()

	got := SemVer()
	assert.NotNil(got, "SemVer must never return nil")
	assert.Equal("1.2.3", got.String(), "SemVer must parse and trim the embedded version string")
}
