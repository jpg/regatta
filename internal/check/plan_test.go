package check

import "testing"

// A run over a list is worth little if it quietly leaves something out. The
// numbers were counted from the files by other means.
func TestPlans(t *testing.T) {
	for _, tt := range []struct {
		name            string
		plan            *plan
		patterns, texts int
	}{
		{"small cases", smallCases(), 4 * (107_012 + 2_366 + 637), 4 * (5_716_884 + 2_366*170 + 637*186)},
		{"real patterns", everyPattern([]*corpus{dotNet()}), 3 * 16_638, 0},
	} {
		patterns, texts := 0, 0
		for n := range tt.plan.batches() {
			for i := range patternsPerBatch {
				if p, ok := tt.plan.pattern(n, i); ok {
					patterns++
					texts += len(p.texts)
				}
			}
		}
		if patterns != tt.patterns || texts != tt.texts {
			t.Errorf("%s: %d patterns with %d texts, want %d and %d", tt.name, patterns, texts, tt.patterns, tt.texts)
		}
		first, _ := tt.plan.pattern(0, 0)
		if again, ok := tt.plan.pattern(tt.plan.batches(), 0); !ok || again.pat != first.pat {
			t.Errorf("%s: the plan does not begin again", tt.name)
		}
	}
}
