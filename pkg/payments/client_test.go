package payments

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSendRenewalReminders(t *testing.T) {
	status := http.StatusOK
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/internal/subscriptions/renewal-reminders", r.URL.Path)
		assert.Equal(t, "key-1", r.Header.Get("x-api-key"))
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"due":1,"lapsed":0,"failed":0}`))
	}))
	defer srv.Close()
	c := New(srv.URL+"/", "key-1")

	require.NoError(t, c.SendRenewalReminders(context.Background()))
	assert.Equal(t, 1, calls)

	status = http.StatusInternalServerError
	assert.ErrorContains(t, c.SendRenewalReminders(context.Background()), "status 500")

	srv.Close()
	assert.Error(t, c.SendRenewalReminders(context.Background()), "peer unreachable")
}

func TestExpirePending(t *testing.T) {
	status := http.StatusOK
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/internal/payments/expire-pending", r.URL.Path)
		assert.Equal(t, "key-1", r.Header.Get("x-api-key"))
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"failed":2}`))
	}))
	defer srv.Close()
	c := New(srv.URL+"/", "key-1")

	require.NoError(t, c.ExpirePending(context.Background()))
	assert.Equal(t, 1, calls)

	status = http.StatusInternalServerError
	assert.ErrorContains(t, c.ExpirePending(context.Background()), "status 500")

	srv.Close()
	assert.Error(t, c.ExpirePending(context.Background()), "peer unreachable")
}
