package headers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)


func TestHeaderParse(t *testing.T) {
	// Test: Valid single header
	headers := NewHeaders()
	data := []byte("Host: localhost:42069\r\n\r\n")
	n, done, err := headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	host, ok := headers.Get("Host")
	assert.True(t, ok)
	assert.Equal(t, "localhost:42069", host)
	assert.Equal(t, 25, n)
	assert.True(t, done)

	// Test: Invalid spacing header
	headers = NewHeaders()
	data = []byte("H@st: localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	headers = NewHeaders()
	data = []byte("Host: localhost:42069\r\nHost: localhost:42069\r\n")
	_, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	host, ok = headers.Get("Host")
	assert.True(t, ok)
	assert.Equal(t, "localhost:42069,localhost:42069", host)
	assert.False(t, done)
}

func TestIsToken(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		// ✅ Valid cases
		{"Host", true},
		{"Content-Type", true},
		{"X_Custom~ID", true},
		{"ETag", true},
		{"Accept", true},
		{"User-Agent", true},
		{"X123", true},
		{"A-B-C", true},
		{"Token!#$%&'*+-.^_`|~", true}, // all specials

		// ❌ Invalid cases
		{"Bad Header", false},   // space not allowed
		{"Weird:Name", false},   // colon not allowed
		{"Name@", false},        // @ not allowed
		{"", true},              // empty is technically valid token (edge case)
		{"😀Emoji", false},      // non-ASCII not allowed
		{"Tab\tName", false},    // tab not allowed
		{"Line\nBreak", false},  // newline not allowed
	}

	for _, tt := range tests {
		actual := isToken([]byte(tt.input))
		assert.Equalf(t, tt.expected, actual, "input: %q", tt.input)
	}
}