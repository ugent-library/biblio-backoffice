package ctx

import (
	"context"
	"net/http"
)

// SnapshotHeader carries the current snapshot id of the publication or dataset
// a page is editing. The page keeps that id in a single place and sends it as
// If-Match for the elements that live on the page itself, marked with
// data-if-match (see assets/js/ui/snapshot.js), so sections that were not
// re-rendered after an edit do not hold on to an outdated snapshot id.
const SnapshotHeader = "X-Snapshot-ID"

const snapshotKey = contextKey("snapshot")

type snapshotFunc func() string

// TrackPublicationSnapshot and TrackDatasetSnapshot make the response carry
// SnapshotHeader when the handler changed the record's snapshot id, i.e. after
// a successful update, and the request's If-Match was the snapshot id the
// record had before that update. Only then is the new snapshot exactly what the
// page had plus this change.
//
// Conflicts, validation errors, other responses that leave the record
// untouched and non-2xx responses do not send it, so the page keeps the
// snapshot it was built from.
// Neither do updates from a page that was already out of date: some handlers
// save without checking If-Match, and the page must not take over a snapshot
// that includes changes it has not seen.
//
// They must come after SetPublication or SetDataset.
func TrackPublicationSnapshot(next http.Handler) http.Handler {
	return trackSnapshot(next, func(r *http.Request) snapshotFunc {
		p := GetPublication(r)
		return func() string { return p.SnapshotID }
	})
}

func TrackDatasetSnapshot(next http.Handler) http.Handler {
	return trackSnapshot(next, func(r *http.Request) snapshotFunc {
		d := GetDataset(r)
		return func() string { return d.SnapshotID }
	})
}

// trackSnapshot remembers the record's snapshot id at the start of the request
// and compares it with the current one right before the response is written.
// The record is the pointer in the request context: repo updates set its new
// SnapshotID in place.
func trackSnapshot(next http.Handler, snapshotOf func(*http.Request) snapshotFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		current := snapshotOf(r)
		initial := current()
		sw := &snapshotWriter{
			ResponseWriter: w,
			current:        current,
			initial:        initial,
			upToDate:       initial != "" && r.Header.Get("If-Match") == initial,
		}
		next.ServeHTTP(sw, r.WithContext(context.WithValue(r.Context(), snapshotKey, current)))
	})
}

// SendSnapshot always sends the record's current snapshot id. Use it on routes
// that render the record as it is now, such as the tabs of a record page:
// what the page shows is then up to date with that snapshot. It must come
// after TrackPublicationSnapshot or TrackDatasetSnapshot.
func SendSnapshot(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if current, ok := r.Context().Value(snapshotKey).(snapshotFunc); ok {
			if id := current(); id != "" {
				w.Header().Set(SnapshotHeader, id)
			}
		}
		next.ServeHTTP(w, r)
	})
}

type snapshotWriter struct {
	http.ResponseWriter
	current  snapshotFunc
	initial  string
	upToDate bool // the request's If-Match was the snapshot id at its start
	done     bool
}

func (w *snapshotWriter) setHeader(code int) {
	if w.done {
		return
	}
	w.done = true
	// an error response can follow a change that was rolled back, e.g. when
	// the second save of a publication-dataset relation fails: the record then
	// holds a snapshot id that was never stored
	if !w.upToDate || code < 200 || code >= 300 {
		return
	}
	if id := w.current(); id != "" && id != w.initial {
		w.Header().Set(SnapshotHeader, id)
	}
}

func (w *snapshotWriter) WriteHeader(code int) {
	w.setHeader(code)
	w.ResponseWriter.WriteHeader(code)
}

func (w *snapshotWriter) Write(b []byte) (int, error) {
	w.setHeader(http.StatusOK) // Write without WriteHeader means 200
	return w.ResponseWriter.Write(b)
}

func (w *snapshotWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
