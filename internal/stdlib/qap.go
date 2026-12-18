package stdlib

import (
	"context"
	"fmt"

	"github.com/quvly/Qasmith/pkg/extension"
	"github.com/quvly/Qasmith/pkg/optimization/plan"
	"github.com/quvly/Qasmith/pkg/optimization/qaoa"
	"github.com/quvly/Qasmith/pkg/optimization/qap"
)

func qapFunction() extension.Function {
	return extension.Function{Name: "qap", Documentation: "Encodes a quadratic assignment problem as an optimization problem.",
		ParameterNames: []string{"flows", "distances"},
		Parameters:     []extension.Parameter{{Rank: 2}, {Rank: 2}},
		Return:         plan.OptimizationProblem().Name(),
		CheckTypes:     checkQAPTypes, Evaluate: evaluateQAP}
}

func checkQAPTypes(_ extension.StaticLimits, types []extension.Type) error {
	flowRow, n, _ := types[0].Array()
	_, flowWidth, _ := flowRow.Array()
	distanceRow, m, _ := types[1].Array()
	_, distanceWidth, _ := distanceRow.Array()
	if n < 2 || n != flowWidth || n != m || n != distanceWidth {
		return fmt.Errorf("QAP requires two square flow and distance matrices of the same size with at least two facilities")
	}
	return nil
}

func evaluateQAP(ctx extension.StaticContext, args []extension.Value) (extension.Value, error) {
	l := ctx.Limits()
	n := len(args[0].Array.Elements)
	if n > l.MaxMatrixElements/n {
		return extension.Value{}, fmt.Errorf("matrix element limit exceeded (maximum %d)", l.MaxMatrixElements)
	}
	if n > l.MaxModelVariables/n {
		return extension.Value{}, fmt.Errorf("optimization variable limit exceeded (maximum %d)", l.MaxModelVariables)
	}
	if err := ctx.Spend(n * n); err != nil {
		return extension.Value{}, err
	}
	flows := make([][]float64, n)
	distances := make([][]float64, n)
	for i := range n {
		flows[i] = make([]float64, n)
		distances[i] = make([]float64, n)
		for j := range n {
			flow, err := numeric(args[0].Array.Elements[i].Array.Elements[j])
			if err != nil {
				return extension.Value{}, fmt.Errorf("flows[%d][%d]: %w", i, j, err)
			}
			distance, err := numeric(args[1].Array.Elements[i].Array.Elements[j])
			if err != nil {
				return extension.Value{}, fmt.Errorf("distances[%d][%d]: %w", i, j, err)
			}
			flows[i][j], distances[i][j] = flow, distance
		}
	}
	// The dense assignment objective has up to n^4 terms before combining.
	if n > 1 && n*n > int(^uint(0)>>1)/n/n {
		return extension.Value{}, fmt.Errorf("structured evaluation work limit exceeded")
	}
	if err := ctx.Spend(n * n * n * n); err != nil {
		return extension.Value{}, err
	}
	problem, err := qap.New(flows, distances)
	if err != nil {
		return extension.Value{}, err
	}
	app, err := qap.Prepare(problem, qap.EncodeOptions{MaxVariables: l.MaxModelVariables})
	if err != nil {
		return extension.Value{}, err
	}
	linear, quadratic := app.QUBO().TermCounts()
	if linear >= l.MaxModelCoefficients || quadratic > l.MaxModelCoefficients-1-linear {
		return extension.Value{}, fmt.Errorf("model coefficient limit exceeded (maximum %d)", l.MaxModelCoefficients)
	}
	model, err := plan.FromPrepared(app.QAOA(), func(ctx context.Context, raw qaoa.Evaluation) (plan.DomainResult, error) {
		result, err := app.Report(ctx, raw, qap.ReferenceOptions{Enabled: true})
		if err != nil {
			return nil, err
		}
		return qap.ReportMetrics{Result: result}, nil
	})
	if err != nil {
		return extension.Value{}, err
	}
	return plan.OptimizationProblem().Pack(model)
}
