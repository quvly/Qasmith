package qap

import (
	"context"
	"fmt"
	"slices"
)

// DefaultClassicalLimit bounds permutation search unless explicitly overridden.
const DefaultClassicalLimit = 8

// MaxClassicalLimit bounds explicitly configured permutation searches.
const MaxClassicalLimit = 10

// ClassicalResult describes the lexicographically first optimal permutation.
type ClassicalResult struct {
	Permutation         []int
	Cost                float64
	OptimalPermutations int
	PermutationsChecked int
}

// SolveClassical enumerates all n! permutations independently of the QUBO.
// A zero limit selects the default.
func SolveClassical(ctx context.Context, p Problem, limit int) (ClassicalResult, error) {
	if limit == 0 {
		limit = DefaultClassicalLimit
	}
	if limit < 2 || limit > MaxClassicalLimit {
		return ClassicalResult{}, fmt.Errorf("classical permutation limit must be between 2 and %d", MaxClassicalLimit)
	}
	n := p.Size()
	if n < 2 {
		return ClassicalResult{}, fmt.Errorf("invalid QAP problem")
	}
	if n > limit {
		return ClassicalResult{}, fmt.Errorf("classical permutation limit is %d facilities (received %d)", limit, n)
	}
	permutation := make([]int, n)
	for i := range permutation {
		permutation[i] = i
	}
	var result ClassicalResult
	for {
		if err := ctx.Err(); err != nil {
			return ClassicalResult{}, err
		}
		cost, err := p.cost(permutation)
		if err != nil {
			return ClassicalResult{}, err
		}
		if result.PermutationsChecked == 0 || cost < result.Cost {
			result.Permutation, result.Cost, result.OptimalPermutations = slices.Clone(permutation), cost, 1
		} else if cost == result.Cost {
			result.OptimalPermutations++
		}
		result.PermutationsChecked++
		if !nextPermutation(permutation) {
			return result, nil
		}
	}
}

func nextPermutation(values []int) bool {
	i := len(values) - 2
	for i >= 0 && values[i] >= values[i+1] {
		i--
	}
	if i < 0 {
		return false
	}
	j := len(values) - 1
	for values[j] <= values[i] {
		j--
	}
	values[i], values[j] = values[j], values[i]
	slices.Reverse(values[i+1:])
	return true
}
