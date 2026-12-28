package controllers

import "testing"

func TestFormatProxyPort(t *testing.T) {
	cases := []struct {
		port     string
		def      string
		expected string
	}{
		{"", "80", ""},
		{"80", "80", ""},
		{"880", "80", ":880"},
		{"", "443", ""},
		{"443", "443", ""},
		{"8443", "443", ":8443"},
	}
	for _, tc := range cases {
		if got := formatProxyPort(tc.port, tc.def); got != tc.expected {
			t.Errorf("formatProxyPort(%q, %q) = %q, want %q", tc.port, tc.def, got, tc.expected)
		}
	}
}
