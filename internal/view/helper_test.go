//nolint:dupl
package view

import (
	"testing"
	"time"

	"github.com/charmbracelet/colorprofile"
	"github.com/stretchr/testify/assert"

	"github.com/ankitpokhrel/jira-cli/pkg/jira"
)

func TestFormatDateTime(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		format   func() string
		expected string
	}{
		{
			name: "it returns input date for invalid date input",
			format: func() string {
				return formatDateTime("2020-12-03 10:00:00", jira.RFC3339, "UTC")
			},
			expected: "2020-12-03 10:00:00",
		},
		{
			name: "it returns input date for invalid input format",
			format: func() string {
				return formatDateTime("2020-12-03 10:00:00", "invalid", "UTC")
			},
			expected: "2020-12-03 10:00:00",
		},
		{
			name: "it format input date from jira date format",
			format: func() string {
				return formatDateTime("2020-12-03T14:05:20.974+0100", jira.RFC3339, "UTC")
			},
			expected: "2020-12-03 13:05:20",
		},
		{
			name: "it format input date from RFC3339 date format",
			format: func() string {
				return formatDateTime("2020-12-13T16:12:00.000Z", time.RFC3339, "UTC")
			},
			expected: "2020-12-13 16:12:00",
		},
		{
			name: "it format input date using proper timezone",
			format: func() string {
				return formatDateTime("2020-12-13T16:12:00.000Z", time.RFC3339, "Asia/Kathmandu")
			},
			expected: "2020-12-13 21:57:00",
		},
	}

	for _, tc := range cases {
		tc := tc

		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.expected, tc.format())
		})
	}
}

func TestPrepareTitle(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "it returns empty string for empty input",
			input:    "",
			expected: "",
		},
		{
			name:     "it returns same title as input",
			input:    "<title>",
			expected: "<title>",
		},
		{
			name:     "it returns same title as input with special characters",
			input:    "<title> $#!",
			expected: "<title> $#!",
		},
		{
			name:     "it replace big brackets in title",
			input:    "[BUG] This is a bug",
			expected: "[BUG[] This is a bug",
		},
	}

	for _, tc := range cases {
		tc := tc

		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.expected, prepareTitle(tc.input))
		})
	}
}

func TestShortenAndPad(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		input    string
		limit    int
		expected string
	}{
		{
			name:     "it returns full string for zero limit",
			input:    "Some text",
			limit:    0,
			expected: "Some text",
		},
		{
			name:     "it returns full string if limit is <= 1",
			input:    "Some text",
			limit:    1,
			expected: "Some text",
		},
		{
			name:     "it returns full string if limit is equal to string len",
			input:    "Some text",
			limit:    9,
			expected: "Some text",
		},
		{
			name:     "it returns shortened string",
			input:    "Some text",
			limit:    5,
			expected: "Some…",
		},
		{
			name:     "it adds padding if string is shorter than the limit",
			input:    "Some text",
			limit:    15,
			expected: "Some text      ",
		},
	}

	for _, tc := range cases {
		tc := tc

		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.expected, shortenAndPad(tc.input, tc.limit))
		})
	}
}

func TestMax(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		input    []int
		expected int
	}{
		{
			name:     "a > b",
			input:    []int{5, 3},
			expected: 5,
		},
		{
			name:     "a < b",
			input:    []int{-5, 5},
			expected: 5,
		},
		{
			name:     "a == b",
			input:    []int{3, 3},
			expected: 3,
		},
	}

	for _, tc := range cases {
		tc := tc

		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.expected, max(tc.input[0], tc.input[1]))
		})
	}
}

func TestMDStyle(t *testing.T) {
	t.Parallel()

	dark := func() bool { return true }
	light := func() bool { return false }

	cases := []struct {
		name       string
		configured string
		isTTY      bool
		isDark     func() bool
		expected   string
	}{
		{"dark terminal", "", true, dark, "dark"},
		{"light terminal", "", true, light, "light"},
		{"auto in a light terminal", "auto", true, light, "light"},
		{"not a terminal", "", false, dark, "notty"},
		{"auto without a terminal", "auto", false, dark, "notty"},
		{"configured style", "dracula", true, light, "dracula"},
		{"configured style without a terminal", "dracula", false, light, "dracula"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.expected, mdStyle(tc.configured, tc.isTTY, tc.isDark))
		})
	}
}

func TestTermRendererColors(t *testing.T) {
	t.Parallel()

	const input = "# Title\n\nSome **bold** text, `code` and a [link](https://example.com).\n\n```go\nfunc main() {}\n```\n"

	const (
		escape    = "\x1b"
		color256  = "8;5;"
		colorTrue = "8;2;"
	)

	cases := []struct {
		name     string
		style    string
		profile  colorprofile.Profile
		contains []string
		excludes []string
	}{
		{"true color", "dracula", colorprofile.TrueColor, []string{colorTrue}, nil},
		{"256 colors", "dracula", colorprofile.ANSI256, []string{color256}, []string{colorTrue}},
		{"16 colors", "dracula", colorprofile.ANSI, []string{escape}, []string{colorTrue, color256}},
		{"no colors", "dracula", colorprofile.ASCII, []string{escape}, []string{colorTrue, color256}},
		{"no terminal", "dracula", colorprofile.NoTTY, nil, []string{escape}},
		{"plain style without a terminal", "notty", colorprofile.NoTTY, nil, []string{escape}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r, err := newTermRenderer(tc.style, tc.profile)
			assert.NoError(t, err)

			out, err := r.Render(input)
			assert.NoError(t, err)
			assert.Contains(t, out, "Title")
			assert.Contains(t, out, "bold")
			for _, s := range tc.contains {
				assert.Contains(t, out, s)
			}
			for _, s := range tc.excludes {
				assert.NotContains(t, out, s)
			}
		})
	}
}

func TestTermRendererUnknownStyle(t *testing.T) {
	t.Parallel()

	_, err := newTermRenderer("no-such-style", colorprofile.TrueColor)
	assert.Error(t, err)
}
