package api

import (
	"net/http"
	"strconv"
	"time"
)

const maxSessionsListed = 200

type sessionSummary struct {
	ID         int64     `json:"id"`
	TopicID    string    `json:"topicId"`
	TopicTitle string    `json:"topicTitle"`
	Overall    float64   `json:"overall"`
	CreatedAt  time.Time `json:"createdAt"`
}

// listSessions: saved tests, newest first.
func listSessions(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if d.Store == nil {
			writeJSON(w, http.StatusOK, []sessionSummary{})
			return
		}
		list, err := d.Store.Sessions(r.Context(), maxSessionsListed)
		if err != nil {
			d.Log.Error("list sessions failed", "err", err)
			writeError(w, http.StatusInternalServerError, "could not read saved tests")
			return
		}
		out := make([]sessionSummary, len(list))
		for i, s := range list {
			t, _ := findTopic(d.Topics, s.TopicID) // a topic file may have been removed since; keep the id
			out[i] = sessionSummary{s.ID, s.TopicID, t.Title, s.Overall, s.CreatedAt}
		}
		writeJSON(w, http.StatusOK, out)
	}
}

// getSession: one saved report, exactly as it was returned after scoring.
func getSession(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || d.Store == nil {
			writeError(w, http.StatusNotFound, "session not found")
			return
		}
		s, ok, err := d.Store.Session(r.Context(), id)
		if err != nil {
			d.Log.Error("get session failed", "err", err)
			writeError(w, http.StatusInternalServerError, "could not read saved test")
			return
		}
		if !ok {
			writeError(w, http.StatusNotFound, "session not found")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(s.Report)
	}
}
