package ctx

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

type record struct{ SnapshotID string }

func serveTracked(rec *record, handler http.HandlerFunc, middleware ...func(http.Handler) http.Handler) *httptest.ResponseRecorder {
	var h http.Handler = handler
	for i := len(middleware) - 1; i >= 0; i-- {
		h = middleware[i](h)
	}

	h = trackSnapshot(h, func(*http.Request) snapshotFunc {
		return func() string { return rec.SnapshotID }
	})

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPut, "/publication/123/abstracts/1", nil)
	h.ServeHTTP(w, r)
	return w
}

func TestSnapshotHeaderSentAfterUpdate(t *testing.T) {
	rec := &record{SnapshotID: "old"}

	w := serveTracked(rec, func(w http.ResponseWriter, r *http.Request) {
		rec.SnapshotID = "new" // what a successful repo update does
		w.Write([]byte("ok"))
	})

	require.Equal(t, "new", w.Header().Get(SnapshotHeader))
}

func TestSnapshotHeaderSentWithExplicitStatus(t *testing.T) {
	rec := &record{SnapshotID: "old"}

	w := serveTracked(rec, func(w http.ResponseWriter, r *http.Request) {
		rec.SnapshotID = "new"
		w.WriteHeader(http.StatusCreated)
	})

	require.Equal(t, http.StatusCreated, w.Code)
	require.Equal(t, "new", w.Header().Get(SnapshotHeader))
}

func TestSnapshotHeaderNotSentWhenUnchanged(t *testing.T) {
	rec := &record{SnapshotID: "old"}

	// e.g. a conflict or validation error: the record was not updated
	w := serveTracked(rec, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("conflict"))
	})

	require.Empty(t, w.Header().Get(SnapshotHeader))
}

func TestSendSnapshotAlwaysSendsCurrentSnapshot(t *testing.T) {
	rec := &record{SnapshotID: "current"}

	w := serveTracked(rec, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("tab"))
	}, SendSnapshot)

	require.Equal(t, "current", w.Header().Get(SnapshotHeader))
}
