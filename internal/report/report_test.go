package report

import (
	"strings"
	"testing"

	"review-sentiment/internal/aspect"
)

// TestAggregateOrder expects aspects sorted by Count descending, stable on ties.
func TestAggregateOrder(t *testing.T) {
	rrs := []aspect.ReviewResult{
		{Overall: 1, Hits: []aspect.AspectHit{{Aspect: "电池", Score: -2}, {Aspect: "屏幕", Score: 1}}},
		{Overall: -1, Hits: []aspect.AspectHit{{Aspect: "电池", Score: -1}}},
		{Overall: 0, Hits: []aspect.AspectHit{{Aspect: "物流", Score: 1}}},
	}
	aggs := Aggregate(rrs)
	if len(aggs) != 3 {
		t.Fatalf("expected 3 aspects, got %d", len(aggs))
	}
	if aggs[0].Aspect != "电池" || aggs[0].Count != 2 {
		t.Errorf("expected 电池 first with count 2, got %s/%d", aggs[0].Aspect, aggs[0].Count)
	}
	if aggs[1].Aspect != "屏幕" {
		t.Errorf("expected 屏幕 second (stable), got %s", aggs[1].Aspect)
	}
	if aggs[2].Aspect != "物流" {
		t.Errorf("expected 物流 third, got %s", aggs[2].Aspect)
	}
	if aggs[0].Avg != -1.5 {
		t.Errorf("expected 电池 avg -1.5, got %v", aggs[0].Avg)
	}
}

// TestAggregateEmpty expects nil input to produce empty output.
func TestAggregateEmpty(t *testing.T) {
	aggs := Aggregate(nil)
	if len(aggs) != 0 {
		t.Errorf("expected 0 aggs for nil input, got %d", len(aggs))
	}
}

// TestRender expects output to contain review lines and a summary section.
func TestRender(t *testing.T) {
	rrs := []aspect.ReviewResult{
		{Overall: 2, Hits: []aspect.AspectHit{{Aspect: "屏幕", Score: 2, Sentence: "屏幕很好"}}},
		{Overall: -2, Hits: []aspect.AspectHit{{Aspect: "电池", Score: -2, Sentence: "电池不行"}}},
	}
	out := Render(rrs)
	if !strings.Contains(out, "positive") {
		t.Error("expected 'positive' in output")
	}
	if !strings.Contains(out, "negative") {
		t.Error("expected 'negative' in output")
	}
	if !strings.Contains(out, "Aspect Summary") {
		t.Error("expected 'Aspect Summary' section")
	}
	if !strings.Contains(out, "Top complaint") {
		t.Error("expected 'Top complaint' section")
	}
	if !strings.Contains(out, "电池") {
		t.Error("expected '电池' in output")
	}
}

// TestRenderNoComplaint expects no top complaint line when all aspects are positive.
func TestRenderNoComplaint(t *testing.T) {
	rrs := []aspect.ReviewResult{
		{Overall: 2, Hits: []aspect.AspectHit{{Aspect: "屏幕", Score: 2}}},
	}
	out := Render(rrs)
	if strings.Contains(out, "Top complaint") {
		t.Error("expected no top complaint for positive-only aspects")
	}
}

// TestRenderEmpty expects nil input to not panic.
func TestRenderEmpty(t *testing.T) {
	_ = Render(nil) // should not panic
}
