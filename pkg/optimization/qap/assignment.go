package qap

import (
	"fmt"

	"github.com/quvly/Qasmith/pkg/optimization/internal/energy"
	"github.com/quvly/Qasmith/pkg/optimization/qaoa"
)

// Violation identifies a failed exactly-one constraint or malformed assignment.
type Violation struct {
	Kind     string
	Index    int
	Count    int
	Expected int
}

// Decoded contains facility-to-location assignment and its original cost only
// for a feasible assignment.
type Decoded struct {
	Feasible    bool
	Permutation []int
	Cost        float64
	Violations  []Violation
}

// Decode validates both families of exactly-one constraints. Permutation maps
// facility i to the selected location.
func (p Problem) Decode(bits []bool) (Decoded, error) {
	e, err := p.Encoding()
	if err != nil {
		return Decoded{}, err
	}
	if len(bits) != e.variables {
		return Decoded{Violations: []Violation{{Kind: "assignment length", Count: len(bits), Expected: e.variables, Index: -1}}}, nil
	}
	n := e.size
	facilityCounts := make([]int, n)
	locationCounts := make([]int, n)
	permutation := make([]int, n)
	var result Decoded
	for i := range n {
		count := 0
		for k := range n {
			if bits[i*n+k] {
				count++
				facilityCounts[i]++
				locationCounts[k]++
				permutation[i] = k
			}
		}
		if count != 1 {
			result.Violations = append(result.Violations, Violation{Kind: "facility occupancy", Index: i, Count: count, Expected: 1})
		}
	}
	for k, count := range locationCounts {
		if count != 1 {
			result.Violations = append(result.Violations, Violation{Kind: "location occupancy", Index: k, Count: count, Expected: 1})
		}
	}
	if len(result.Violations) != 0 {
		return result, nil
	}
	cost, err := p.Cost(permutation)
	if err != nil {
		return Decoded{}, err
	}
	result.Feasible = true
	result.Permutation = permutation
	result.Cost = cost
	return result, nil
}

// DecodeBitstring applies Qasmith's measurement order, with variable zero first.
func (p Problem) DecodeBitstring(pattern string) (Decoded, error) {
	bits, err := qaoa.DecodeBitstring(pattern)
	if err != nil {
		return Decoded{}, err
	}
	return p.Decode(bits)
}

// Cost validates a facility-to-location permutation and evaluates the original
// matrix objective.
func (p Problem) Cost(permutation []int) (float64, error) {
	n := p.Size()
	if n < 2 || len(permutation) != n {
		return 0, fmt.Errorf("permutation must assign %d facilities", n)
	}
	seen := make([]bool, n)
	for _, location := range permutation {
		if err := energy.Index(location, n); err != nil {
			return 0, err
		}
		if seen[location] {
			return 0, fmt.Errorf("location %d is assigned more than once", location)
		}
		seen[location] = true
	}
	return p.cost(permutation)
}

func (p Problem) cost(permutation []int) (float64, error) {
	var sum energy.Sum
	for i := range p.Size() {
		for j := range p.Size() {
			if err := sum.Add(p.flows[i][j] * p.distances[permutation[i]][permutation[j]]); err != nil {
				return 0, fmt.Errorf("assignment cost: %w", err)
			}
		}
	}
	return sum.Value()
}
