package hhclient

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestClient_SearchVacancies(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/vacancies", r.URL.Path)
		require.Equal(t, "test-agent", r.Header.Get("HH-User-Agent"))
		require.Equal(t, "test-agent", r.Header.Get("User-Agent"))
		require.Equal(t, "golang", r.URL.Query().Get("text"))
		require.Equal(t, "113", r.URL.Query().Get("area"))
		_, _ = w.Write([]byte(`{"found":1,"pages":1,"page":0,"per_page":100,"items":[{"id":"1","name":"Go dev"}]}`))
	}))
	defer ts.Close()

	c := New("test-agent")
	c.base = ts.URL
	out, err := c.SearchVacancies(context.Background(), SearchParams{
		Text:             "golang",
		Area:             "113",
		ProfessionalRole: "96",
		PerPage:          100,
	})
	require.NoError(t, err)
	require.Equal(t, 1, out.Found)
	require.Len(t, out.Items, 1)
	require.Equal(t, "1", out.Items[0].IDString())
}

func TestClient_GetVacancy(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/vacancies/42", r.URL.Path)
		payload := map[string]any{
			"id": "42", "name": "Dev", "archived": false,
			"employer":   map[string]string{"id": "7", "name": "ACME"},
			"area":       map[string]string{"id": "1", "name": "MSK"},
			"experience": map[string]string{"id": "moreThan6", "name": "6+"},
			"salary":     map[string]any{"from": 100000.0, "to": 200000.0, "currency": "RUR", "gross": true},
		}
		_ = json.NewEncoder(w).Encode(payload)
	}))
	defer ts.Close()
	c := New("ua")
	c.base = ts.URL
	d, raw, err := c.GetVacancy(context.Background(), "42")
	require.NoError(t, err)
	require.NotNil(t, d)
	require.Equal(t, "42", d.IDString())
	require.NotEmpty(t, raw)
	eid, ok := EmployerID(d.Employer)
	require.True(t, ok)
	require.Equal(t, int64(7), eid)
	aid, ok := AreaID(d.Area)
	require.True(t, ok)
	require.Equal(t, 1, aid)
	s := ParseSalary(d.Salary)
	require.NotNil(t, s)
	require.NotNil(t, s.From)
	require.Equal(t, "RUR", s.Currency)
}

func TestClient_WithLimiter(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})

	var calls int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		_, _ = w.Write([]byte(`{"found":0,"items":[]}`))
	}))
	defer ts.Close()

	c := New("ua", WithRedisLimiter(rdb, "hh:rl:test", 100, 10))
	c.base = ts.URL
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, err = c.SearchVacancies(ctx, SearchParams{Text: "x"})
	require.NoError(t, err)
	require.Equal(t, 1, calls)
}
