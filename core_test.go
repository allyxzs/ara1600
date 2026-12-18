package main

import "testing"

func TestCatalogSafeAndComplete(t *testing.T) {
	if len(catalog) < 8 { t.Fatalf("catalog=%d", len(catalog)) }
	for _, e := range catalog {
		if e.Safety == "" || len(e.Steps) < 3 || len(e.Materials) == 0 { t.Errorf("incomplete %s", e.ID) }
	}
}
func TestPlanRanksWhatYouCanDoNow(t *testing.T) {
	r, err := analyze(Input{Materials: []string{"string", "coins", "ruler", "phone timer"}, Minutes: 45})
	if err != nil { t.Fatal(err) }
	if r.Plans[0].Experiment.ID != "pendulum" || len(r.Plans[0].Missing) != 0 {
		t.Fatalf("top=%s missing=%v", r.Plans[0].Experiment.ID, r.Plans[0].Missing)
	}
}
func TestTopicFilterAndError(t *testing.T) {
	r, err := analyze(Input{Topic: "waves", Minutes: 20})
	if err != nil || len(r.Plans) != 1 || r.Plans[0].Experiment.ID != "sound-ruler" { t.Fatalf("%v %+v", err, r) }
	if _, err := analyze(Input{Topic: "plasma"}); err == nil { t.Fatal("expected error") }
	if _, err := analyze(Input{Minutes: -1}); err == nil { t.Fatal("expected minutes error") }
}
func TestDemoDeterministic(t *testing.T) {
	a, b := demoResult(), demoResult()
	if a.ReferenceDate != "2026-12-18" || a.Plans[0].Experiment.ID != b.Plans[0].Experiment.ID { t.Fatal("demo not deterministic") }
}
