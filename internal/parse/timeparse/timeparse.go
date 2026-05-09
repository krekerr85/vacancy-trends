package timeparse

import "time"

var layouts = []string{
	time.RFC3339,
	"2006-01-02T15:04:05-07:00",
	"2006-01-02",
}

// ParseHH tries common hh.ru datetime formats.
func ParseHH(s string) (*time.Time, bool) {
	s = trimTZ(s)
	for _, l := range layouts {
		if t, err := time.Parse(l, s); err == nil {
			tt := t.UTC()
			return &tt, true
		}
	}
	return nil, false
}

func trimTZ(s string) string {
	// hh sometimes returns +03:00 as unicode plus - leave as is
	return s
}
