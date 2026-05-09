//go:build integration

package integration

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	"hhru-parser/internal/storage/postgres"

	_ "github.com/lib/pq"
	"github.com/ory/dockertest/v3"
	"github.com/ory/dockertest/v3/docker"
	"github.com/stretchr/testify/require"
)

func TestPostgresListLanguages_smoke(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" && os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("integration: set RUN_INTEGRATION=1 or run in GitHub Actions")
	}

	pool, err := dockertest.NewPool("")
	require.NoError(t, err)

	resource, err := pool.RunWithOptions(&dockertest.RunOptions{
		Repository: "postgres",
		Tag:        "16-alpine",
		Env: []string{
			"POSTGRES_USER=hhru",
			"POSTGRES_PASSWORD=hhru",
			"POSTGRES_DB=hhru",
		},
	}, func(hc *docker.HostConfig) {
		hc.AutoRemove = true
		hc.RestartPolicy = docker.RestartPolicy{Name: "no"}
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = pool.Purge(resource)
	})

	dsn := fmt.Sprintf("postgres://hhru:hhru@localhost:%s/hhru?sslmode=disable", resource.GetPort("5432/tcp"))

	var db *sql.DB
	require.Eventually(t, func() bool {
		var err error
		db, err = sql.Open("postgres", dsn)
		if err != nil {
			return false
		}
		return db.Ping() == nil
	}, 30*time.Second, 500*time.Millisecond)
	defer db.Close()

	_, err = db.Exec(`
CREATE TABLE languages (
    id SERIAL PRIMARY KEY,
    code TEXT UNIQUE NOT NULL,
    display_name TEXT NOT NULL,
    search_query TEXT NOT NULL
);
INSERT INTO languages (code, display_name, search_query) VALUES ('go','Go','golang');
`)
	require.NoError(t, err)

	ctx := context.Background()
	st, err := postgres.New(ctx, dsn)
	require.NoError(t, err)
	defer st.Close()

	langs, err := st.ListLanguages(ctx)
	require.NoError(t, err)
	require.Len(t, langs, 1)
	require.Equal(t, "go", langs[0].Code)
}
