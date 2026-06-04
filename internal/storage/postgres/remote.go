package postgres

// vacancyRemoteHaystackSQL is a lowercased text blob for remote detection (alias v).
func vacancyRemoteHaystackSQL() string {
	return `lower(concat_ws(' ',
		v.name,
		COALESCE(v.description, ''),
		COALESCE(v.conditions, ''),
		COALESCE(v.location, '')
	))`
}

// vacancyRemoteSQL is a SQL expression (references alias v) for remote-friendly vacancies.
func vacancyRemoteSQL() string {
	h := vacancyRemoteHaystackSQL()
	return `(v.schedule = 'remote'
		OR lower(trim(v.source)) IN ('remoteok', 'arbeitnow')
		OR ` + h + ` LIKE '%удалён%'
		OR ` + h + ` LIKE '%удален%'
		OR ` + h + ` LIKE '%remote work%'
		OR ` + h + ` LIKE '%удаленная%'
		OR ` + h + ` LIKE '%удалённая%'
		OR COALESCE(v.location, '') ILIKE '%remote%')`
}
