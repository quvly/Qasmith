// Package qap models quadratic assignment problems over permutations.
package qap

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"slices"

	"github.com/quvly/Qasmith/pkg/optimization/internal/energy"
)

// JSONSchema identifies the versioned QAP input format.
const JSONSchema = "qasmith.qap.v1"

// Problem is a validated pair of square matrices. Flows[i][j] is the interaction
// between facilities i and j, and distances[k][l] is the cost of placing them
// at locations k and l.
//
// Copies share read-only matrices. JSON decoding replaces the receiving value.
type Problem struct {
	flows       [][]float64
	distances   [][]float64
	name        string
	maxFlow     float64
	maxDistance float64
	maxProduct  float64
	symmetric   bool
}

// New validates and copies two equal-sized square matrices. Entries may be any
// finite float64. They need not be nonnegative, symmetric, or zero on the
// diagonal.
func New(flows, distances [][]float64) (Problem, error) {
	n := len(flows)
	if n < 2 {
		return Problem{}, fmt.Errorf("QAP requires at least two facilities and locations")
	}
	if len(distances) != n {
		return Problem{}, fmt.Errorf("distance matrix has %d rows, expected %d", len(distances), n)
	}
	if n > int(^uint(0)>>1)/n {
		return Problem{}, fmt.Errorf("QAP size is too large")
	}
	for i := range n {
		if len(flows[i]) != n {
			return Problem{}, fmt.Errorf("flows[%d] has %d entries, expected %d", i, len(flows[i]), n)
		}
		if len(distances[i]) != n {
			return Problem{}, fmt.Errorf("distances[%d] has %d entries, expected %d", i, len(distances[i]), n)
		}
	}

	p := Problem{
		flows:     make([][]float64, n),
		distances: make([][]float64, n),
		symmetric: true,
	}
	for i := range n {
		p.flows[i] = slices.Clone(flows[i])
		p.distances[i] = slices.Clone(distances[i])
		for j := range n {
			flow, distance := flows[i][j], distances[i][j]
			if !energy.Finite(flow) {
				return Problem{}, fmt.Errorf("flows[%d][%d] must be finite", i, j)
			}
			if !energy.Finite(distance) {
				return Problem{}, fmt.Errorf("distances[%d][%d] must be finite", i, j)
			}
			p.maxFlow = max(p.maxFlow, math.Abs(flow))
			p.maxDistance = max(p.maxDistance, math.Abs(distance))
			p.symmetric = p.symmetric && flow == flows[j][i] && distance == distances[j][i]
		}
	}
	p.maxProduct = p.maxFlow * p.maxDistance
	if !energy.Finite(p.maxProduct) {
		return Problem{}, fmt.Errorf("flow-distance product exceeds the finite Float64 range")
	}
	return p, nil
}

// Size returns the number of facilities and locations.
func (p Problem) Size() int { return len(p.flows) }

// Name returns the optional problem name.
func (p Problem) Name() string { return p.name }

// Symmetric reports whether both matrices are symmetric.
func (p Problem) Symmetric() bool { return p.symmetric }

// MaxFlow returns the largest absolute flow coefficient.
func (p Problem) MaxFlow() float64 { return p.maxFlow }

// MaxDistance returns the largest absolute distance coefficient.
func (p Problem) MaxDistance() float64 { return p.maxDistance }

// MaxProduct returns a bound on the absolute value of every objective term.
func (p Problem) MaxProduct() float64 { return p.maxProduct }

// Flow returns the interaction between facilities i and j.
func (p Problem) Flow(i, j int) (float64, error) {
	if err := energy.Index(i, p.Size()); err != nil {
		return 0, err
	}
	if err := energy.Index(j, p.Size()); err != nil {
		return 0, err
	}
	return p.flows[i][j], nil
}

// Distance returns the placement cost between locations k and l.
func (p Problem) Distance(k, l int) (float64, error) {
	if err := energy.Index(k, p.Size()); err != nil {
		return 0, err
	}
	if err := energy.Index(l, p.Size()); err != nil {
		return 0, err
	}
	return p.distances[k][l], nil
}

// UnmarshalJSON validates the schema and matrices before replacing the receiver.
func (p *Problem) UnmarshalJSON(data []byte) error {
	d := json.NewDecoder(bytes.NewReader(data))
	open, err := d.Token()
	if err != nil {
		return err
	}
	if open != json.Delim('{') {
		return fmt.Errorf("expected QAP JSON object")
	}
	var schema, name string
	var flows, distances [][]*float64
	fields := map[string]any{"schema": &schema, "name": &name, "flows": &flows, "distances": &distances}
	seen := make(map[string]bool)
	for d.More() {
		token, err := d.Token()
		if err != nil {
			return err
		}
		key := token.(string)
		field, exists := fields[key]
		if !exists || seen[key] {
			return fmt.Errorf("unknown or duplicate QAP field %q", key)
		}
		var raw json.RawMessage
		if err := d.Decode(&raw); err != nil {
			return err
		}
		if bytes.Equal(raw, []byte("null")) {
			return fmt.Errorf("%s cannot be null", key)
		}
		if err := json.Unmarshal(raw, field); err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		seen[key] = true
	}
	if _, err := d.Token(); err != nil {
		return err
	}
	if _, err := d.Token(); err != io.EOF {
		return fmt.Errorf("unexpected data after QAP object")
	}
	for _, key := range []string{"schema", "flows", "distances"} {
		if !seen[key] {
			return fmt.Errorf("missing QAP field %q", key)
		}
	}
	if schema != JSONSchema {
		return fmt.Errorf("unsupported QAP schema %q", schema)
	}
	flowMatrix, err := decimalMatrix(flows, "flows")
	if err != nil {
		return err
	}
	distanceMatrix, err := decimalMatrix(distances, "distances")
	if err != nil {
		return err
	}
	next, err := New(flowMatrix, distanceMatrix)
	if err != nil {
		return err
	}
	next.name = name
	*p = next
	return nil
}

func decimalMatrix(values [][]*float64, field string) ([][]float64, error) {
	matrix := make([][]float64, len(values))
	for i, row := range values {
		matrix[i] = make([]float64, len(row))
		for j, value := range row {
			if value == nil {
				return nil, fmt.Errorf("%s[%d][%d] cannot be null", field, i, j)
			}
			matrix[i][j] = *value
		}
	}
	return matrix, nil
}
