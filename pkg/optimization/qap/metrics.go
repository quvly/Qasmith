package qap

import (
	"fmt"

	"github.com/quvly/Qasmith/pkg/optimization/plan"
)

// ReportMetrics adapts a typed assignment report to the generic plan display API.
type ReportMetrics struct{ Result }

func (r ReportMetrics) Metrics() []plan.Metric {
	metrics := []plan.Metric{
		{Label: "Feasible samples", Value: fmt.Sprint(r.FeasibleSamples)},
		{Label: "Infeasible samples", Value: fmt.Sprint(r.InfeasibleSamples)},
		{Label: "Feasibility rate", Value: fmt.Sprintf("%.6f", r.FeasibilityRate)},
	}
	if r.BestFeasible == nil {
		metrics = append(metrics, plan.Metric{Label: "Best feasible permutation", Value: "none observed"})
	} else {
		metrics = append(metrics, plan.Metric{Label: "Best feasible permutation", Value: fmt.Sprint(r.BestFeasible.Decoded.Permutation)},
			plan.Metric{Label: "Best feasible objective", Value: fmt.Sprint(r.BestFeasible.Decoded.Cost)})
	}
	if r.Classical != nil {
		metrics = append(metrics, plan.Metric{Label: "Classical optimal permutation", Value: fmt.Sprint(r.Classical.Permutation)},
			plan.Metric{Label: "Classical optimal objective", Value: fmt.Sprint(r.Classical.Cost)},
			plan.Metric{Label: "Optimal permutation samples", Value: fmt.Sprint(r.OptimalPermutationSamples)},
			plan.Metric{Label: "Optimal permutation sample rate", Value: fmt.Sprintf("%.6f", *r.OptimalSampleRate)})
	}
	return metrics
}
