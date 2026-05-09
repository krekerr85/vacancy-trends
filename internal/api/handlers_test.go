package api

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_parseRange(t *testing.T) {
	q := url.Values{}
	q.Set("from", "2025-01-01")
	q.Set("to", "2025-01-31")
	from, to, ok := parseRange(q)
	require.True(t, ok)
	require.Equal(t, "2025-01-01", from.UTC().Format("2006-01-02"))
	require.Equal(t, "2025-01-31", to.UTC().Format("2006-01-02"))
}

func Test_parseRange_invalid(t *testing.T) {
	q := url.Values{}
	_, _, ok := parseRange(q)
	require.False(t, ok)
}
