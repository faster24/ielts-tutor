package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"speak/backend/internal/chat"
	"speak/backend/internal/score"
	"speak/backend/internal/topic"
)

const (
	maxScoreBody      = 256 << 10
	maxScoreAnswers   = 20 // 5 questions + 5 follow-ups, with room for longer topics
	maxAnswerChars    = 2000
	maxQuestionChars  = 200             // follow-up line text sent back by the client
	scoreTimeout      = 3 * time.Minute // sonnet writes reasons and a better answer for each answer
	disclaimerMessage = "Estimated band, not an official IELTS score."
)

type scoreRequest struct {
	Answers []struct {
		QID        string         `json:"qid"`
		IsFollowUp bool           `json:"isFollowUp"`
		Question   string         `json:"question"` // used only for follow-ups; main questions come from the topic file
		Transcript string         `json:"transcript"`
		Features   score.Features `json:"features"`
	} `json:"answers"`
}

type criterionOut struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	Band   int    `json:"band"`
	Reason string `json:"reason"`
}

type reportAnswer struct {
	QID        string         `json:"qid"`
	Question   string         `json:"question"`
	IsFollowUp bool           `json:"isFollowUp"`
	Transcript string         `json:"transcript"`
	Features   score.Features `json:"features"`
	Notes      string         `json:"notes"`
	Better     string         `json:"better"`
}

// Report is the end-of-test result shown to the learner (and stored by session-history).
type Report struct {
	TopicID    string         `json:"topicId"`
	TopicTitle string         `json:"topicTitle"`
	Overall    float64        `json:"overall"`
	Criteria   []criterionOut `json:"criteria"`
	Answers    []reportAnswer `json:"answers"`
	Disclaimer string         `json:"disclaimer"`
	SessionID  int64          `json:"sessionId,omitempty"` // 0 if the report could not be saved
}

// scoreHandler: all answers of one test -> Claude band assessment -> Report with the IELTS-rounded overall band.
func scoreHandler(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		t, ok := findTopic(d.Topics, r.PathValue("id"))
		if !ok {
			writeError(w, http.StatusNotFound, "topic not found")
			return
		}
		var req scoreRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxScoreBody)).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "expected JSON {answers: [...]}")
			return
		}
		rep, in, msg := buildReport(t, req)
		if msg != "" {
			writeError(w, http.StatusBadRequest, msg)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), scoreTimeout)
		defer cancel()
		start := time.Now()
		a, err := d.Chat.Score(ctx, in)
		if err != nil {
			d.Log.Error("score failed", "err", err)
			writeError(w, http.StatusBadGateway, "scoring failed, please try again")
			return
		}
		rep.Criteria = []criterionOut{
			{"fc", "Fluency and Coherence", a.FC.Band, a.FC.Reason},
			{"lr", "Lexical Resource", a.LR.Band, a.LR.Reason},
			{"gra", "Grammatical Range and Accuracy", a.GRA.Band, a.GRA.Reason},
			{"p", "Pronunciation", a.P.Band, a.P.Reason},
		}
		rep.Overall = score.Overall(a.FC.Band, a.LR.Band, a.GRA.Band, a.P.Band)
		for i := range rep.Answers {
			rep.Answers[i].Notes, rep.Answers[i].Better = a.Answers[i].Notes, a.Answers[i].Better
		}
		d.Log.Info("topic scored", "topic", t.ID, "answers", len(in), "overall", rep.Overall,
			"score_ms", time.Since(start).Milliseconds())
		rep.SessionID = saveReport(r.Context(), d, rep)
		writeJSON(w, http.StatusOK, rep)
	}
}

// buildReport validates the client's answers (trust boundary) and prepares the scorer input. msg != "" means 400.
func buildReport(t topic.Topic, req scoreRequest) (Report, []chat.ScoreAnswer, string) {
	if len(req.Answers) == 0 || len(req.Answers) > maxScoreAnswers {
		return Report{}, nil, fmt.Sprintf("need 1 to %d answers", maxScoreAnswers)
	}
	rep := Report{TopicID: t.ID, TopicTitle: t.Title, Disclaimer: disclaimerMessage}
	var in []chat.ScoreAnswer
	for _, a := range req.Answers {
		question, ok := findQuestion([]topic.Topic{t}, t.ID, a.QID)
		if !ok {
			return Report{}, nil, "unknown question " + a.QID
		}
		if a.IsFollowUp {
			question = strings.TrimSpace(a.Question)
			if question == "" || len(question) > maxQuestionChars {
				return Report{}, nil, "follow-up answers need the follow-up question (max 200 chars)"
			}
		}
		text := strings.TrimSpace(a.Transcript)
		if text == "" || len(text) > maxAnswerChars {
			return Report{}, nil, "each transcript must be 1 to 2000 characters"
		}
		rep.Answers = append(rep.Answers, reportAnswer{QID: a.QID, Question: question, IsFollowUp: a.IsFollowUp,
			Transcript: text, Features: a.Features})
		in = append(in, chat.ScoreAnswer{Question: question, Transcript: text, Measures: measures(a.Features)})
	}
	return rep, in, ""
}

func measures(f score.Features) string {
	return fmt.Sprintf("words=%d speaking time=%.1fs words/min=%.0f pauses over 1s=%d mean pause=%.2fs mean ASR confidence=%.2f unclear words=%q",
		f.Words, f.SpanS, f.WPM, f.LongPauses, f.MeanPauseS, f.MeanConfidence, f.LowConfidence)
}

func findTopic(topics []topic.Topic, id string) (topic.Topic, bool) {
	for _, t := range topics {
		if t.ID == id {
			return t, true
		}
	}
	return topic.Topic{}, false
}

// saveReport stores the report; a storage failure is logged and the learner still gets the report (id 0).
func saveReport(ctx context.Context, d Deps, rep Report) int64 {
	if d.Store == nil {
		return 0
	}
	body, err := json.Marshal(rep)
	if err == nil {
		var id int64
		if id, err = d.Store.SaveSession(ctx, rep.TopicID, rep.Overall, body); err == nil {
			return id
		}
	}
	d.Log.Error("save session failed", "err", err)
	return 0
}
