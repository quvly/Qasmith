package qap

import (
	"fmt"
	"math"

	"github.com/quvly/Qasmith/pkg/optimization/internal/energy"
	"github.com/quvly/Qasmith/pkg/optimization/qubo"
)

// Encoding maps facility-major variables. Variable i*n+k represents assigning
// facility i to location k.
type Encoding struct {
	size, variables int
}

// Encoding constructs the facility-major binary mapping for this problem.
func (p Problem) Encoding() (Encoding, error) {
	n := p.Size()
	if n < 2 || n > int(^uint(0)>>1)/n {
		return Encoding{}, fmt.Errorf("invalid QAP encoding size")
	}
	return Encoding{size: n, variables: n * n}, nil
}

// Variables returns the number of binary assignment variables.
func (e Encoding) Variables() int { return e.variables }

// Index maps a facility and a zero-based location to a variable index.
func (e Encoding) Index(facility, location int) (int, error) {
	if facility < 0 || facility >= e.size {
		return 0, fmt.Errorf("facility %d is outside [0, %d)", facility, e.size)
	}
	if location < 0 || location >= e.size {
		return 0, fmt.Errorf("location %d is outside [0, %d)", location, e.size)
	}
	return facility*e.size + location, nil
}

// Variable returns the facility and location for a variable index.
func (e Encoding) Variable(index int) (facility, location int, err error) {
	if err := energy.Index(index, e.variables); err != nil {
		return 0, 0, err
	}
	return index / e.size, index % e.size, nil
}

// UniformFeasibility is n! / 2^(n^2): the probability that a fair random
// bitstring describes a permutation.
func (e Encoding) UniformFeasibility() float64 {
	if e.variables == 0 {
		return 0
	}
	p := 1.0
	for i := 1; i <= e.size; i++ {
		p *= math.Ldexp(float64(i), -e.size)
	}
	return p
}

// DefaultPenalty returns a conservative weight that separates every infeasible
// assignment from every feasible permutation. An explicit penalty can be used
// if this fails.
func (p Problem) DefaultPenalty() (float64, error) {
	n := p.Size()
	if n < 2 {
		return 0, fmt.Errorf("invalid QAP problem")
	}
	n2 := float64(n) * float64(n)
	bound := (n2*n2 + n2) * p.maxProduct
	penalty := 2 * bound
	if penalty < 1 {
		penalty = 1
	}
	// Each of the 2n constraints can deviate from one by at most n-1.
	maxViolation := 2 * float64(n) * float64(n-1) * float64(n-1)
	if !energy.Finite(penalty) || penalty <= bound || !energy.Finite(penalty*maxViolation) {
		return 0, fmt.Errorf("automatic penalty exceeds Float64 range; rescale matrices or specify a positive penalty explicitly")
	}
	return penalty, nil
}

// DefaultMaxVariables is the default encoding cap. QAP uses n^2 variables and
// materializes up to n^4 objective terms, so the default is deliberately small.
const DefaultMaxVariables = 256

// EncodeOptions configures the QUBO encoding. Nil Penalty selects the automatic
// weight, and zero MaxVariables selects DefaultMaxVariables.
type EncodeOptions struct {
	Penalty      *float64
	MaxVariables int
}

// ToQUBO constructs the assignment objective and applies generic exactly-one
// penalties to every facility and every location.
func ToQUBO(p Problem, opts EncodeOptions) (qubo.Model, Encoding, error) {
	e, err := p.Encoding()
	if err != nil {
		return qubo.Model{}, Encoding{}, err
	}
	limit := opts.MaxVariables
	if limit == 0 {
		limit = DefaultMaxVariables
	}
	if limit < 1 || e.variables > limit {
		return qubo.Model{}, Encoding{}, fmt.Errorf("QAP encoding needs %d variables, limit is %d", e.variables, limit)
	}
	penalty, err := resolvePenalty(p, opts.Penalty)
	if err != nil {
		return qubo.Model{}, Encoding{}, err
	}
	model, err := buildQUBO(p, e, penalty)
	if err != nil {
		return qubo.Model{}, Encoding{}, err
	}
	return model, e, nil
}

func resolvePenalty(p Problem, custom *float64) (float64, error) {
	if custom == nil {
		return p.DefaultPenalty()
	}
	if !energy.Finite(*custom) || *custom <= 0 {
		return 0, fmt.Errorf("penalty must be positive and finite")
	}
	return *custom, nil
}

func buildQUBO(p Problem, e Encoding, penalty float64) (qubo.Model, error) {
	b, err := qubo.New(e.variables)
	if err != nil {
		return qubo.Model{}, err
	}
	n := e.size
	for i := range n {
		for j := range n {
			flow := p.flows[i][j]
			if flow == 0 {
				continue
			}
			for k := range n {
				for l := range n {
					distance := p.distances[k][l]
					if distance == 0 {
						continue
					}
					if err := b.AddQuadratic(i*n+k, j*n+l, flow*distance); err != nil {
						return qubo.Model{}, fmt.Errorf("objective term: %w", err)
					}
				}
			}
		}
	}
	ids := make([]int, n)
	for i := range n {
		for k := range n {
			ids[k] = i*n + k
		}
		if err := b.AddExactlyOne(ids, penalty); err != nil {
			return qubo.Model{}, fmt.Errorf("facility %d constraint: %w", i, err)
		}
	}
	for k := range n {
		for i := range n {
			ids[i] = i*n + k
		}
		if err := b.AddExactlyOne(ids, penalty); err != nil {
			return qubo.Model{}, fmt.Errorf("location %d constraint: %w", k, err)
		}
	}
	return b.Build()
}
