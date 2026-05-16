package hhclient

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetchApplicationAccessToken_OK(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method %s", r.Method)
		}
		b, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(b), "grant_type=client_credentials") {
			t.Fatalf("body: %s", b)
		}
		if r.Header.Get("HH-User-Agent") != "app/1 (a@b.c)" {
			t.Fatalf("ua: %q", r.Header.Get("HH-User-Agent"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"tok","token_type":"bearer","expires_in":3600}`))
	}))
	defer ts.Close()

	old := OAuthTokenURL
	OAuthTokenURL = ts.URL
	defer func() { OAuthTokenURL = old }()

	tok, exp, err := FetchApplicationAccessToken(context.Background(), "app/1 (a@b.c)", "id", "sec")
	if err != nil {
		t.Fatal(err)
	}
	if tok != "tok" || exp != 3600 {
		t.Fatalf("got %q %d", tok, exp)
	}
}

func TestFetchApplicationAccessToken_ErrorJSON(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"invalid_client","error_description":"bad"}`))
	}))
	defer ts.Close()

	old := OAuthTokenURL
	OAuthTokenURL = ts.URL
	defer func() { OAuthTokenURL = old }()

	_, _, err := FetchApplicationAccessToken(context.Background(), "app/1 (a@b.c)", "x", "y")
	if err == nil || !strings.Contains(err.Error(), "invalid_client") {
		t.Fatalf("err=%v", err)
	}
}
