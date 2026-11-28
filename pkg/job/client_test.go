package job

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCleanupExpiredUsesInternalRouteAndAPIKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodDelete, r.Method)
		require.Equal(t, "/internal/jobs/expired", r.URL.Path)
		require.Equal(t, "secret", r.Header.Get("x-api-key"))
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	require.NoError(t, New(server.URL, "secret").CleanupExpired(context.Background()))
}

func TestRunDueSourcesUsesInternalRouteAndAPIKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/internal/sources/run-due" || r.Header.Get("x-api-key") != "key" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()
	if err := New(server.URL, "key").RunDueSources(context.Background()); err != nil {
		t.Fatal(err)
	}

	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusBadGateway) }))
	defer failing.Close()
	if err := New(failing.URL, "key").RunDueSources(context.Background()); err == nil {
		t.Fatal("a failed call must return an error")
	}
}

func TestAlertsUseInternalRoutesAndAPIKey(t *testing.T) {
	status := http.StatusOK
	var paths []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "secret", r.Header.Get("x-api-key"))
		paths = append(paths, r.URL.Path)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"sent":1,"failed":0}`))
	}))
	defer server.Close()
	c := New(server.URL+"/", "secret")

	require.NoError(t, c.SendClosingAlerts(context.Background()))
	require.NoError(t, c.SendMatchAlerts(context.Background()))
	require.Equal(t, []string{"/internal/alerts/closing", "/internal/alerts/matches"}, paths)

	status = http.StatusInternalServerError
	require.ErrorContains(t, c.SendClosingAlerts(context.Background()), "closing alerts returned status 500")
	require.ErrorContains(t, c.SendMatchAlerts(context.Background()), "match alerts returned status 500")

	server.Close()
	require.ErrorContains(t, c.SendMatchAlerts(context.Background()), "send match alerts")
}

func TestFillLogosPostsLimitAndReadsCounts(t *testing.T) {
	status := http.StatusAccepted
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/internal/logos/fill", r.URL.Path)
		require.Equal(t, "secret", r.Header.Get("x-api-key"))
		var body map[string]int
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		require.Equal(t, 20, body["limit"])
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"started":true}`))
	}))
	defer server.Close()
	c := New(server.URL+"/", "secret")

	got, err := c.FillLogos(context.Background(), 20)
	require.NoError(t, err)
	require.Equal(t, LogoFill{Started: true}, got)

	status = http.StatusInternalServerError
	_, err = c.FillLogos(context.Background(), 20)
	require.ErrorContains(t, err, "logo fill returned status 500")

	server.Close()
	_, err = c.FillLogos(context.Background(), 20)
	require.ErrorContains(t, err, "fill logos")
}

func TestAutoPublishBooksPostsEmptyBodyAndReadsStarted(t *testing.T) {
	status := http.StatusAccepted
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/internal/books/auto-publish", r.URL.Path)
		require.Equal(t, "secret", r.Header.Get("x-api-key"))
		require.Equal(t, "application/json", r.Header.Get("Content-Type"))
		var body map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		require.Empty(t, body)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"started":true}`))
	}))
	defer server.Close()
	c := New(server.URL+"/", "secret")

	got, err := c.AutoPublishBooks(context.Background())
	require.NoError(t, err)
	require.Equal(t, BooksAutoPublish{Started: true}, got)

	status = http.StatusInternalServerError
	_, err = c.AutoPublishBooks(context.Background())
	require.ErrorContains(t, err, "books auto-publish returned status 500")

	server.Close()
	_, err = c.AutoPublishBooks(context.Background())
	require.ErrorContains(t, err, "auto-publish books")
}
