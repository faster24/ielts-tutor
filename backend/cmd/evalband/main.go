// Command evalband checks the band scorer on authored answer sets (eval/topic-fixtures) through the real
// score handler and Claude scorer, in-process (no servers, nothing saved).
//
// Gates: per topic, mean overall bands rise with the fixtures' target bands (ordering); per fixture,
// repeated scores spread by at most -max-spread (consistency). Exit 1 if a gate fails.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"speak/backend/internal/api"
	"speak/backend/internal/chat"
	"speak/backend/internal/config"
	"speak/backend/internal/topic"
)

type fixture struct {
	File       string          `json:"file"`
	TopicID    string          `json:"topicId"`
	TargetBand float64         `json:"targetBand"`
	Answers    json.RawMessage `json:"answers"`
}

type result struct {
	File       string    `json:"file"`
	TopicID    string    `json:"topicId"`
	TargetBand float64   `json:"targetBand"`
	Overalls   []float64 `json:"overalls"`
	Mean       float64   `json:"mean"`
	Spread     float64   `json:"spread"`
	Errors     []string  `json:"errors,omitempty"`
}

type report struct {
	Date          string   `json:"date"`
	ScoreModel    string   `json:"scoreModel"`
	Runs          int      `json:"runs"`
	MaxSpread     float64  `json:"maxSpread"`
	Results       []result `json:"results"`
	OrderingOK    bool     `json:"orderingOk"`
	ConsistencyOK bool     `json:"consistencyOk"`
	MeanAbsError  float64  `json:"meanAbsErrorVsTarget"` // info only: fixtures' target bands are our own estimates
	Failures      []string `json:"failures"`
}

func main() {
	cfg := config.Load()
	fixturesDir := flag.String("fixtures", "../eval/topic-fixtures", "fixture folder")
	out := flag.String("out", "", "report path (default ../eval/reports/<date>-band.json)")
	runs := flag.Int("runs", 3, "scores per fixture")
	maxSpread := flag.Float64("max-spread", 0.5, "consistency gate: max overall band spread per fixture")
	parallel := flag.Int("parallel", 4, "concurrent Claude calls")
	flag.Parse()

	topics, err := topic.Load(filepath.Join(cfg.ResourcesDir, "topics"))
	must(err)
	fixtures, err := loadFixtures(*fixturesDir)
	must(err)
	claude := chat.New(cfg.ClaudeBin, cfg.ClaudeModel)
	claude.ScoreModel = cfg.ScoreModel
	h := api.NewRouter(api.Deps{Chat: claude, Topics: topics, Log: slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))})

	results := make([]result, len(fixtures))
	var wg sync.WaitGroup
	var mu sync.Mutex
	sem := make(chan struct{}, *parallel)
	for i, f := range fixtures {
		results[i] = result{File: f.File, TopicID: f.TopicID, TargetBand: f.TargetBand}
		for range *runs {
			wg.Add(1)
			go func() {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				overall, err := scoreOnce(h, f)
				mu.Lock()
				defer mu.Unlock()
				if err != nil {
					results[i].Errors = append(results[i].Errors, err.Error())
					return
				}
				results[i].Overalls = append(results[i].Overalls, overall)
				fmt.Fprintf(os.Stderr, "%-28s target %.1f -> %.1f\n", f.File, f.TargetBand, overall)
			}()
		}
	}
	wg.Wait()

	rep := evaluate(results, *runs, *maxSpread)
	rep.Date, rep.ScoreModel = time.Now().Format("2006-01-02"), cfg.ScoreModel
	path := *out
	if path == "" {
		path = filepath.Join("..", "eval", "reports", rep.Date+"-band.json")
	}
	must(os.MkdirAll(filepath.Dir(path), 0o755))
	body, _ := json.MarshalIndent(rep, "", "  ")
	must(os.WriteFile(path, append(body, '\n'), 0o644))

	for _, r := range rep.Results {
		fmt.Printf("%-28s target %.1f  mean %.2f  spread %.1f  %v\n", r.File, r.TargetBand, r.Mean, r.Spread, r.Overalls)
	}
	fmt.Printf("ordering: %v  consistency (spread <= %.1f): %v  mean |error| vs target: %.2f\nreport: %s\n",
		pass(rep.OrderingOK), *maxSpread, pass(rep.ConsistencyOK), rep.MeanAbsError, path)
	if len(rep.Failures) > 0 {
		for _, f := range rep.Failures {
			fmt.Println("FAIL:", f)
		}
		os.Exit(1)
	}
}

// evaluate fills mean/spread and applies the two gates.
func evaluate(results []result, runs int, maxSpread float64) report {
	rep := report{Runs: runs, MaxSpread: maxSpread, OrderingOK: true, ConsistencyOK: true, Failures: []string{}}
	byTopic := map[string][]result{}
	var absErr float64
	for i := range results {
		r := &results[i]
		if len(r.Overalls) < runs {
			rep.ConsistencyOK = false
			rep.Failures = append(rep.Failures, fmt.Sprintf("%s: %d of %d runs failed: %v", r.File, runs-len(r.Overalls), runs, r.Errors))
		}
		if len(r.Overalls) > 0 {
			sort.Float64s(r.Overalls)
			var sum float64
			for _, o := range r.Overalls {
				sum += o
			}
			r.Mean = sum / float64(len(r.Overalls))
			r.Spread = r.Overalls[len(r.Overalls)-1] - r.Overalls[0]
			absErr += abs(r.Mean - r.TargetBand)
		}
		if r.Spread > maxSpread {
			rep.ConsistencyOK = false
			rep.Failures = append(rep.Failures, fmt.Sprintf("%s: spread %.1f > %.1f (%v)", r.File, r.Spread, maxSpread, r.Overalls))
		}
		byTopic[r.TopicID] = append(byTopic[r.TopicID], *r)
	}
	if len(results) > 0 {
		rep.MeanAbsError = absErr / float64(len(results))
	}
	topicIDs := make([]string, 0, len(byTopic))
	for id := range byTopic {
		topicIDs = append(topicIDs, id)
	}
	sort.Strings(topicIDs)
	for _, id := range topicIDs {
		rs := byTopic[id]
		sort.Slice(rs, func(a, b int) bool { return rs[a].TargetBand < rs[b].TargetBand })
		for k := 1; k < len(rs); k++ {
			if rs[k].Mean <= rs[k-1].Mean {
				rep.OrderingOK = false
				rep.Failures = append(rep.Failures, fmt.Sprintf("%s: target %.1f scored %.2f, not above target %.1f's %.2f",
					id, rs[k].TargetBand, rs[k].Mean, rs[k-1].TargetBand, rs[k-1].Mean))
			}
		}
	}
	rep.Results = results
	return rep
}

func scoreOnce(h http.Handler, f fixture) (float64, error) {
	body, _ := json.Marshal(map[string]json.RawMessage{"answers": f.Answers})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/topics/"+f.TopicID+"/score", bytes.NewReader(body)))
	if rec.Code != http.StatusOK {
		return 0, fmt.Errorf("score %d: %s", rec.Code, bytes.TrimSpace(rec.Body.Bytes()))
	}
	var rep struct {
		Overall float64 `json:"overall"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &rep); err != nil {
		return 0, err
	}
	return rep.Overall, nil
}

func loadFixtures(dir string) ([]fixture, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil || len(files) == 0 {
		return nil, fmt.Errorf("no fixtures in %s (%v)", dir, err)
	}
	sort.Strings(files)
	var out []fixture
	for _, p := range files {
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		var f fixture
		if err := json.Unmarshal(data, &f); err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		f.File = filepath.Base(p)
		out = append(out, f)
	}
	return out, nil
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

func pass(ok bool) string {
	if ok {
		return "PASS"
	}
	return "FAIL"
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "evalband:", err)
		os.Exit(2)
	}
}
