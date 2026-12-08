package api

import (
	"net/http"

	"speak/backend/internal/topic"
)

type topicSummary struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	QuestionCount int    `json:"questionCount"`
}

func listTopics(topics []topic.Topic) http.HandlerFunc {
	list := make([]topicSummary, len(topics))
	for i, t := range topics {
		list[i] = topicSummary{t.ID, t.Title, len(t.Questions)}
	}
	return func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, http.StatusOK, list) }
}

func getTopic(topics []topic.Topic) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		for _, t := range topics {
			if t.ID == r.PathValue("id") {
				writeJSON(w, http.StatusOK, t)
				return
			}
		}
		writeError(w, http.StatusNotFound, "topic not found")
	}
}
