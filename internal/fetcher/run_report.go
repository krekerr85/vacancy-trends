package fetcher

import (
	"time"
)

// RunReport summarizes one fetcher invocation (written to logs as structured fields).
type RunReport struct {
	RunID     string           `json:"run_id"`
	DayUTC    string           `json:"day_utc"`
	StartedAt time.Time        `json:"started_at"`
	FinishedAt time.Time       `json:"finished_at"`
	Duration  string           `json:"duration"`
	Sources   []SourceRunStats `json:"sources"`
}

// SourceRunStats is per-source aggregate for one run.
type SourceRunStats struct {
	Name          string         `json:"name"`
	FetchedByLang map[string]int `json:"fetched_by_language"`
	Archived      int64          `json:"archived"`
}

func sumFetched(byLang map[string]int) int {
	n := 0
	for _, v := range byLang {
		n += v
	}
	return n
}

// TotalFetched returns upsert rows processed for this source in the run (sum over languages).
func (s SourceRunStats) TotalFetched() int {
	return sumFetched(s.FetchedByLang)
}
