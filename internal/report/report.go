// Package report aggregates aspect-level analysis results and renders the
// final text report: per-review lines, an aspect summary table and the top
// complaint aspect.
package report

import (
	"fmt"
	"sort"
	"strings"

	"review-sentiment/internal/aspect"
)

// AspectAgg summarizes all hits of one aspect across reviews.
type AspectAgg struct {
	Aspect string
	Count  int
	Avg    float64
}

// Aggregate returns per-aspect mention counts and average scores.
// Results are sorted by Count descending, stable (ties keep first-seen order).
func Aggregate(rrs []aspect.ReviewResult) []AspectAgg {
	type aggData struct {
		count int
		sum   float64
	}
	var order []string
	data := make(map[string]*aggData)

	for _, rr := range rrs {
		for _, hit := range rr.Hits {
			d, ok := data[hit.Aspect]
			if !ok {
				d = &aggData{}
				data[hit.Aspect] = d
				order = append(order, hit.Aspect)
			}
			d.count++
			d.sum += hit.Score
		}
	}

	var result []AspectAgg
	for _, name := range order {
		d := data[name]
		avg := 0.0
		if d.count > 0 {
			avg = d.sum / float64(d.count)
		}
		result = append(result, AspectAgg{
			Aspect: name,
			Count:  d.count,
			Avg:    avg,
		})
	}

	// Stable sort by Count descending
	sort.SliceStable(result, func(i, j int) bool {
		return result[i].Count > result[j].Count
	})

	return result
}

// Render produces the full text report for the analyzed reviews.
// Each review gets one line (index/polarity/aspect hits).
// A summary table and top complaint aspect are appended at the end.
func Render(rrs []aspect.ReviewResult) string {
	var b strings.Builder
	for i, r := range rrs {
		pol := aspect.Polarity(r.Overall)
		b.WriteString(fmt.Sprintf("review %d: %s (%.2f)", i+1, pol, r.Overall))
		for _, h := range r.Hits {
			b.WriteString(fmt.Sprintf(" | %s %.2f", h.Aspect, h.Score))
		}
		b.WriteString("\n")
	}

	aggs := Aggregate(rrs)
	if len(aggs) == 0 {
		return b.String()
	}

	b.WriteString("\n--- Aspect Summary ---\n")
	b.WriteString(fmt.Sprintf("%-12s %5s %8s\n", "Aspect", "Count", "Avg"))
	for _, a := range aggs {
		b.WriteString(fmt.Sprintf("%-12s %5d %8.2f\n", a.Aspect, a.Count, a.Avg))
	}

	// Top complaint: most negative Avg among aspects with Avg < 0
	var topComplaint *AspectAgg
	for i := range aggs {
		if aggs[i].Avg < 0 {
			if topComplaint == nil || aggs[i].Avg < topComplaint.Avg {
				topComplaint = &aggs[i]
			}
		}
	}
	if topComplaint != nil {
		b.WriteString(fmt.Sprintf("\nTop complaint: %s (avg %.2f)\n", topComplaint.Aspect, topComplaint.Avg))
	}

	return b.String()
}
