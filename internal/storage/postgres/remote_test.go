package postgres

import (
	"strings"
	"testing"
)

func TestVacancyRemoteSQL_usesHaystack(t *testing.T) {
	sql := vacancyRemoteSQL()
	for _, sub := range []string{"v.schedule = 'remote'", "remoteok", "удалён", "v.name"} {
		if !strings.Contains(sql, sub) {
			t.Fatalf("missing %q", sub)
		}
	}
}
