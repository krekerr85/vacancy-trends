package hhclient

import (
	"encoding/json"
	"testing"
)

func TestVacancyMetaIDs_workFormat(t *testing.T) {
	d := &VacancyDetail{
		Experience: json.RawMessage(`{"id":"between3And6"}`),
		EmploymentForm: json.RawMessage(`{"id":"FULL"}`),
		WorkFormat: json.RawMessage(`[{"id":"REMOTE"}]`),
	}
	exp, emp, sched := VacancyMetaIDs(d)
	if exp != "between3And6" || emp != "full" || sched != "remote" {
		t.Fatalf("got %q %q %q", exp, emp, sched)
	}
}

func TestWorkFormatSchedule_hybrid(t *testing.T) {
	if got := WorkFormatSchedule(json.RawMessage(`[{"id":"HYBRID"}]`)); got != "hybrid" {
		t.Fatalf("got %q", got)
	}
}
