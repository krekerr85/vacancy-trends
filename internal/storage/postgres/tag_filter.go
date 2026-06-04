package postgres

import "strings"

// vacancyTagSQLFilter returns an AND-clause for validated tag slugs (empty tag → no filter).
func vacancyTagSQLFilter(tag string) string {
	switch strings.TrimSpace(strings.ToLower(tag)) {
	case "remote":
		return ` AND ` + vacancyRemoteSQL()
	case "hybrid":
		return ` AND v.schedule = 'hybrid'`
	case "office":
		return ` AND v.schedule IN ('fullDay','flexible','shift','flyInFlyOut')`
	case "full":
		return ` AND v.employment = 'full'`
	case "noexp":
		return ` AND v.experience = 'noExperience'`
	case "rf":
		return ` AND (
			COALESCE(v.description,'') ILIKE '%граждане рф%'
			OR COALESCE(v.description,'') ILIKE '%только рф%'
			OR COALESCE(v.conditions,'') ILIKE '%граждане рф%'
		)`
	default:
		return ""
	}
}
