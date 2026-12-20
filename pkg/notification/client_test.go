package notification

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSendActivationNudgesUsesInternalRouteAndAPIKey(t *testing.T) {
	status := http.StatusOK
	body := `{"no_cv":2,"easy_apply":1}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/internal/nudges/activation", r.URL.Path)
		require.Equal(t, "secret", r.Header.Get("x-api-key"))
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()
	c := New(server.URL+"/", "secret")

	res, err := c.SendActivationNudges(context.Background())
	require.NoError(t, err)
	require.Equal(t, ActivationNudges{NoCV: 2, EasyApply: 1}, res)

	body = "not json"
	_, err = c.SendActivationNudges(context.Background())
	require.ErrorContains(t, err, "read activation nudges response")

	status = http.StatusInternalServerError
	_, err = c.SendActivationNudges(context.Background())
	require.ErrorContains(t, err, "activation nudges returned status 500")

	server.Close()
	_, err = c.SendActivationNudges(context.Background())
	require.ErrorContains(t, err, "send activation nudges")
}
