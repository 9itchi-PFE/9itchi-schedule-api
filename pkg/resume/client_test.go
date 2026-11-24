package resume

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSendTipsUsesInternalRouteAndAPIKey(t *testing.T) {
	status := http.StatusOK
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/internal/tips/send", r.URL.Path)
		require.Equal(t, "secret", r.Header.Get("x-api-key"))
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"sent":2,"failed":0}`))
	}))
	defer server.Close()
	c := New(server.URL+"/", "secret")

	require.NoError(t, c.SendTips(context.Background()))
	require.Equal(t, 1, calls)

	status = http.StatusInternalServerError
	require.ErrorContains(t, c.SendTips(context.Background()), "cv tips returned status 500")

	server.Close()
	require.ErrorContains(t, c.SendTips(context.Background()), "send cv tips")
}
