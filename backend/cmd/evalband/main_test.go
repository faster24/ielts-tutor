package main

import "testing"

func TestEvaluateGates(t *testing.T) {
	ok := []result{
		{File: "a4", TopicID: "a", TargetBand: 4, Overalls: []float64{4, 4.5, 4}},
		{File: "a7", TopicID: "a", TargetBand: 7, Overalls: []float64{7, 6.5, 7}},
	}
	rep := evaluate(ok, 3, 0.5)
	if !rep.OrderingOK || !rep.ConsistencyOK || len(rep.Failures) != 0 {
		t.Fatalf("want pass: %+v", rep)
	}
	if rep.Results[0].Spread != 0.5 || rep.Results[1].Mean < 6.8 || rep.Results[1].Mean > 6.9 {
		t.Fatalf("stats: %+v", rep.Results)
	}

	swapped := []result{
		{File: "a4", TopicID: "a", TargetBand: 4, Overalls: []float64{6, 6, 6}},
		{File: "a7", TopicID: "a", TargetBand: 7, Overalls: []float64{6, 6, 6}}, // equal is not "above"
	}
	if rep := evaluate(swapped, 3, 0.5); rep.OrderingOK || !rep.ConsistencyOK {
		t.Fatalf("want ordering fail only: %+v", rep)
	}

	noisy := []result{{File: "a4", TopicID: "a", TargetBand: 4, Overalls: []float64{4, 5, 4}}}
	if rep := evaluate(noisy, 3, 0.5); rep.ConsistencyOK {
		t.Fatal("spread 1.0: want consistency fail")
	}

	failedRun := []result{{File: "a4", TopicID: "a", TargetBand: 4, Overalls: []float64{4, 4}, Errors: []string{"502"}}}
	if rep := evaluate(failedRun, 3, 0.5); rep.ConsistencyOK || len(rep.Failures) == 0 {
		t.Fatal("missing run: want fail")
	}
}
