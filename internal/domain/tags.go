package domain

import (
	"strings"
)

// VacancyTagInput is used to derive UI tags for a vacancy row.
type VacancyTagInput struct {
	Source      string
	Schedule    string
	Employment  string
	Experience  string
	Location    string
	Description string
	Conditions  string
}

// VacancyTags returns human-readable tags (remote, employment, experience, citizenship, etc.).
func VacancyTags(in VacancyTagInput) []string {
	var tags []string
	src := strings.ToLower(strings.TrimSpace(in.Source))
	sched := normKey(in.Schedule)
	emp := normKey(in.Employment)
	exp := normKey(in.Experience)
	loc := strings.ToLower(strings.TrimSpace(in.Location))
	hay := strings.ToLower(in.Description + " " + in.Conditions + " " + in.Location)

	switch sched {
	case "remote", "удаленнаяработа", "удалённаяработа":
		tags = append(tags, "Удалёнка")
	case "flexible", "гибкийграфик":
		tags = append(tags, "Гибкий график")
	case "hybrid":
		tags = append(tags, "Гибрид")
	case "flyinflyout", "вахтовыйметод":
		tags = append(tags, "Вахта")
	case "shift", "сменныйграфик":
		tags = append(tags, "Сменный график")
	case "fullday", "полныйдень":
		tags = append(tags, "Офис")
	}

	if src == "remoteok" || src == "arbeitnow" {
		tags = append(tags, "Удалёнка")
	}
	if strings.Contains(hay, "удалён") || strings.Contains(hay, "удален") || strings.Contains(hay, "remote") {
		if !containsTag(tags, "Удалёнка") {
			tags = append(tags, "Удалёнка")
		}
	}
	if strings.Contains(hay, "гибрид") || strings.Contains(hay, "hybrid") {
		tags = append(tags, "Гибрид")
	}

	switch emp {
	case "full", "полнаязанятость":
		tags = append(tags, "Полная занятость")
	case "part", "частичнаязанятость":
		tags = append(tags, "Частичная")
	case "project", "проектнаяработа":
		tags = append(tags, "Проект")
	case "probation", "стажировка":
		tags = append(tags, "Стажировка")
	}

	switch exp {
	case "noexperience", "нетопыта":
		tags = append(tags, "Без опыта")
	case "between1and3", "от1года до3лет":
		tags = append(tags, "1–3 года")
	case "between3and6", "от3до6лет":
		tags = append(tags, "3–6 лет")
	case "morethan6", "более6лет":
		tags = append(tags, "6+ лет")
	}

	if citizenshipRF(hay) {
		tags = append(tags, "Только РФ")
	} else if src == "hh" && russianLocation(loc) && sched != "remote" && !strings.Contains(hay, "relocate") {
		tags = append(tags, "РФ")
	}

	return dedupeTags(tags)
}

func normKey(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "-", "")
	s = strings.ReplaceAll(s, "_", "")
	return s
}

func citizenshipRF(hay string) bool {
	phrases := []string{
		"только граждане рф",
		"гражданство рф",
		"гражданство россии",
		"только рф",
		"только для граждан рф",
		"citizenship russia",
	}
	for _, p := range phrases {
		if strings.Contains(hay, p) {
			return true
		}
	}
	return false
}

func russianLocation(loc string) bool {
	if loc == "" {
		return true
	}
	foreign := []string{"кипр", "cyprus", "серб", "serbia", "польш", "poland", "герман", "germany", "usa", "сша", "remote", "европ"}
	for _, f := range foreign {
		if strings.Contains(loc, f) {
			return false
		}
	}
	return true
}

func containsTag(tags []string, want string) bool {
	for _, t := range tags {
		if t == want {
			return true
		}
	}
	return false
}

func dedupeTags(tags []string) []string {
	seen := make(map[string]bool, len(tags))
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		if t == "" || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	return out
}
