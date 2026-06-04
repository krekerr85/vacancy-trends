package api

import "testing"

func Test_parseTag(t *testing.T) {
	if parseTag("remote") != "remote" {
		t.Fatal("remote")
	}
	if parseTag("UNKNOWN") != "" {
		t.Fatal("unknown")
	}
}
