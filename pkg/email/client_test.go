package email

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDispatchUsesInternalRouteAndAPIKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/internal/emails/11111111-1111-1111-1111-111111111111/dispatch", r.URL.Path)
		require.Equal(t, "secret", r.Header.Get("x-api-key"))
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	require.NoError(t, New(server.URL, "secret").Dispatch(context.Background(), "11111111-1111-1111-1111-111111111111"))
}
