package domain

import "testing"

func TestVacancyTags_remoteAndRF(t *testing.T) {
	tags := VacancyTags(VacancyTagInput{
		Source:     "hh",
		Schedule:   "remote",
		Employment: "full",
		Experience: "between3And6",
		Location:   "Москва",
	})
	if !containsTag(tags, "Удалёнка") || !containsTag(tags, "Полная занятость") || !containsTag(tags, "3–6 лет") {
		t.Fatalf("tags=%v", tags)
	}
}

func TestVacancyTags_citizenship(t *testing.T) {
	tags := VacancyTags(VacancyTagInput{
		Source:      "hh",
		Description: "Требуется только граждане РФ",
	})
	if !containsTag(tags, "Только РФ") {
		t.Fatalf("tags=%v", tags)
	}
}
