package qap_test

import (
	"context"
	"encoding/json"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/quvly/Qasmith/pkg/optimization/bruteforce"
	"github.com/quvly/Qasmith/pkg/optimization/qaoa"
	"github.com/quvly/Qasmith/pkg/optimization/qap"
)

var (
	threeFlows = [][]float64{{0, 4, 1}, {4, 0, 2}, {1, 2, 0}}
	threeCosts = [][]float64{{0, 5, 3}, {5, 0, 1}, {3, 1, 0}}
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func close(a, b float64) bool { return math.Abs(a-b) <= 1e-12+1e-12*math.Max(math.Abs(a), math.Abs(b)) }

func threeProblem(t *testing.T) qap.Problem {
	t.Helper()
	p, err := qap.New(threeFlows, threeCosts)
	must(t, err)
	return p
}

func assignmentBits(n int, permutation []int) []bool {
	bits := make([]bool, n*n)
	for facility, location := range permutation {
		bits[facility*n+location] = true
	}
	return bits
}

func TestProblemValidationAndCopies(t *testing.T) {
	p := threeProblem(t)
	if p.Size() != 3 || !p.Symmetric() || p.MaxFlow() != 4 || p.MaxDistance() != 5 || p.MaxProduct() != 20 {
		t.Fatal(p)
	}
	if flow, err := p.Flow(1, 2); err != nil || flow != 2 {
		t.Fatalf("flow %g %v", flow, err)
	}
	if cost, err := p.Distance(2, 0); err != nil || cost != 3 {
		t.Fatalf("distance %g %v", cost, err)
	}
	if _, err := p.Flow(3, 0); err == nil {
		t.Fatal("accepted invalid flow index")
	}
	if _, err := p.Distance(0, -1); err == nil {
		t.Fatal("accepted invalid distance index")
	}
	flows, costs := make([][]float64, 3), make([][]float64, 3)
	for i := range 3 {
		flows[i], costs[i] = append([]float64(nil), threeFlows[i]...), append([]float64(nil), threeCosts[i]...)
	}
	q, err := qap.New(flows, costs)
	must(t, err)
	flows[0][1] = 999
	costs[2][0] = -999
	if value, _ := q.Flow(0, 1); value != 4 {
		t.Fatalf("flows were not copied: %g", value)
	}
	if value, _ := q.Distance(2, 0); value != 3 {
		t.Fatalf("distances were not copied: %g", value)
	}
	for _, tc := range []struct {
		flows, costs [][]float64
		reason       string
	}{
		{[][]float64{{0}}, [][]float64{{0}}, "at least two"},
		{[][]float64{{0, 1}, {1, 0}}, [][]float64{{0, 1}}, "distance matrix"},
		{[][]float64{{0, 1}, {1}}, [][]float64{{0, 1}, {1, 0}}, "flows[1]"},
		{[][]float64{{0, 1}, {1, 0}}, [][]float64{{0, 1}, {1}}, "distances[1]"},
		{[][]float64{{0, math.NaN()}, {1, 0}}, [][]float64{{0, 1}, {1, 0}}, "flows[0][1]"},
		{[][]float64{{0, 1}, {1, 0}}, [][]float64{{0, math.Inf(1)}, {1, 0}}, "distances[0][1]"},
		{[][]float64{{math.MaxFloat64, 0}, {0, 0}}, [][]float64{{math.MaxFloat64, 0}, {0, 0}}, "product"},
	} {
		if _, err := qap.New(tc.flows, tc.costs); err == nil || !strings.Contains(err.Error(), tc.reason) {
			t.Fatalf("wanted %s, got %v", tc.reason, err)
		}
	}
}

func TestJSON(t *testing.T) {
	const good = `{"schema":"qasmith.qap.v1","name":"example","flows":[[0,4,1],[4,0,2],[1,2,0]],"distances":[[0,5,3],[5,0,1],[3,1,0]]}`
	var p qap.Problem
	must(t, json.Unmarshal([]byte(good), &p))
	if p.Name() != "example" || p.Size() != 3 || !p.Symmetric() {
		t.Fatal("valid JSON did not populate problem")
	}
	for _, bad := range []string{
		"null", "{}", strings.Replace(good, "qap.v1", "qap.v2", 1),
		strings.Replace(good, `"flows":[[0,4,1]`, "", 1),
		strings.Replace(good, `"name":"example",`, `"name":"example","name":"again",`, 1),
		strings.Replace(good, `"name":"example",`, `"unknown":1,"name":"example",`, 1),
		strings.Replace(good, `"flows":[[0,4,1]`, `"flows":[[0,4,null]`, 1),
		strings.Replace(good, `0,4,1`, `0,4,1e999`, 1),
	} {
		if err := json.Unmarshal([]byte(bad), &p); err == nil {
			t.Fatalf("accepted %s", bad)
		}
	}
}

func TestQAPLIBAndSolution(t *testing.T) {
	const data = `3
0 4 1
4 0 2
1 2 0
0 5 3
5 0 1
3 1 0
`
	p, err := qap.ParseQAPLIB(strings.NewReader(data))
	must(t, err)
	cost, err := p.Cost([]int{1, 2, 0})
	must(t, err)
	if cost != 30 {
		t.Fatalf("cost %g, want 30", cost)
	}
	if _, err := qap.ParseQAPLIB(strings.NewReader(data + "1\n")); err == nil || !strings.Contains(err.Error(), "unexpected") {
		t.Fatalf("accepted trailing QAPLIB data: %v", err)
	}
	if _, err := qap.ParseQAPLIB(strings.NewReader("3\n0 1\n")); err == nil {
		t.Fatal("accepted truncated QAPLIB data")
	}
	solution, err := qap.ParseQAPLIBSolution(strings.NewReader("3 30\n2 3 1\n"))
	must(t, err)
	if solution.Size != 3 || solution.Value != 30 || !reflect.DeepEqual(solution.Permutation, []int{1, 2, 0}) {
		t.Fatal(solution)
	}
	for _, bad := range []string{"3 30\n2 2 1", "3 30\n2 3", "3 30\n2 3 1 4", "2 1\n1 1"} {
		if _, err := qap.ParseQAPLIBSolution(strings.NewReader(bad)); err == nil {
			t.Fatalf("accepted bad solution %q", bad)
		}
	}
}

func TestEncodingAndClassical(t *testing.T) {
	p := threeProblem(t)
	e, err := p.Encoding()
	must(t, err)
	if e.Variables() != 9 || e.UniformFeasibility() != 6.0/512.0 {
		t.Fatal("wrong encoding size or baseline")
	}
	for facility := range 3 {
		for location := range 3 {
			index, err := e.Index(facility, location)
			must(t, err)
			f, l, err := e.Variable(index)
			must(t, err)
			if f != facility || l != location {
				t.Fatalf("inverse %d/%d", f, l)
			}
		}
	}
	if _, err := e.Index(3, 0); err == nil {
		t.Fatal("accepted invalid facility")
	}
	if _, _, err := e.Variable(9); err == nil {
		t.Fatal("accepted invalid index")
	}
	best, err := qap.SolveClassical(context.Background(), p, 0)
	must(t, err)
	if best.Cost != 30 || best.OptimalPermutations != 1 || best.PermutationsChecked != 6 ||
		!reflect.DeepEqual(best.Permutation, []int{1, 2, 0}) {
		t.Fatalf("classical %+v", best)
	}
	if _, err := qap.SolveClassical(context.Background(), p, 2); err == nil {
		t.Fatal("accepted too-small classical limit")
	}
}

func TestQUBOExhaustive(t *testing.T) {
	negativeFlows := [][]float64{{0, -1}, {2, 0}}
	negativeCosts := [][]float64{{0, 3}, {-2, 1}}
	for _, tc := range []struct {
		name            string
		flows, costs    [][]float64
		best            float64
		optPermutations int
	}{
		{"three", threeFlows, threeCosts, 30, 1},
		{"negative", negativeFlows, negativeCosts, -7, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := qap.New(tc.flows, tc.costs)
			must(t, err)
			penalty, err := p.DefaultPenalty()
			must(t, err)
			model, e, err := qap.ToQUBO(p, qap.EncodeOptions{})
			must(t, err)
			best, err := qap.SolveClassical(context.Background(), p, 0)
			must(t, err)
			if best.Cost != tc.best || best.OptimalPermutations != tc.optPermutations {
				t.Fatalf("classical %+v", best)
			}
			ground, err := bruteforce.Solve(model)
			must(t, err)
			if ground.Energy != best.Cost {
				t.Fatalf("QUBO minimum %g, classical %g", ground.Energy, best.Cost)
			}
			n := p.Size()
			var feasible, optimal int
			for mask := 0; mask < 1<<e.Variables(); mask++ {
				bits := make([]bool, e.Variables())
				for i := range bits {
					bits[i] = mask&(1<<i) != 0
				}
				var selected [][2]int
				var objective, violation, penaltyDirect float64
				for i := range n {
					rows := 0
					for k := range n {
						if bits[i*n+k] {
							selected = append(selected, [2]int{i, k})
							rows++
						}
					}
					delta := float64(rows - 1)
					penaltyDirect += penalty * delta * delta
					violation += delta * delta
				}
				for k := range n {
					cols := 0
					for i := range n {
						if bits[i*n+k] {
							cols++
						}
					}
					delta := float64(cols - 1)
					penaltyDirect += penalty * delta * delta
					violation += delta * delta
				}
				for _, a := range selected {
					for _, b := range selected {
						objective += tc.flows[a[0]][b[0]] * tc.costs[a[1]][b[1]]
					}
				}
				energy, err := model.Evaluate(bits)
				must(t, err)
				if !close(energy, objective+penaltyDirect) {
					t.Fatalf("mask %d energy %g, components %g + %g", mask, energy, objective, penaltyDirect)
				}
				decoded, err := p.Decode(bits)
				must(t, err)
				if decoded.Feasible {
					feasible++
					if violation != 0 || !close(decoded.Cost, objective) || !close(energy, decoded.Cost) {
						t.Fatalf("feasible mask %d inconsistent: %+v", mask, decoded)
					}
					if energy == ground.Energy {
						optimal++
					}
				} else if violation == 0 || energy <= ground.Energy {
					t.Fatalf("invalid mask %d did not exceed optimum: %+v energy %g", mask, decoded, energy)
				}
			}
			if feasible != factorial(n) {
				t.Fatalf("feasible=%d, want %d", feasible, factorial(n))
			}
			if optimal != tc.optPermutations {
				t.Fatalf("optimal=%d, want %d", optimal, tc.optPermutations)
			}
		})
	}
}

func factorial(n int) int {
	result := 1
	for i := 2; i <= n; i++ {
		result *= i
	}
	return result
}

func TestDecoderAndPermutationCost(t *testing.T) {
	p := threeProblem(t)
	decoded, err := p.Decode(assignmentBits(3, []int{1, 2, 0}))
	must(t, err)
	if !decoded.Feasible || decoded.Cost != 30 || !reflect.DeepEqual(decoded.Permutation, []int{1, 2, 0}) {
		t.Fatal(decoded)
	}
	invalid, err := p.Decode(make([]bool, 9))
	must(t, err)
	if invalid.Feasible || len(invalid.Violations) != 6 || invalid.Permutation != nil {
		t.Fatal(invalid)
	}
	short, err := p.Decode([]bool{true})
	must(t, err)
	if short.Feasible || len(short.Violations) != 1 || short.Violations[0].Kind != "assignment length" {
		t.Fatal(short)
	}
	if _, err := p.Cost([]int{0, 0, 1}); err == nil {
		t.Fatal("accepted repeated location")
	}
	if _, err := p.Cost([]int{0, 1}); err == nil {
		t.Fatal("accepted wrong permutation length")
	}
	bitDecoded, err := p.DecodeBitstring("010001100")
	must(t, err)
	if !bitDecoded.Feasible || !reflect.DeepEqual(bitDecoded.Permutation, []int{1, 2, 0}) {
		t.Fatal(bitDecoded)
	}
	if _, err := p.DecodeBitstring("bad"); err == nil {
		t.Fatal("accepted malformed bitstring")
	}
	if _, err := qaoa.DecodeBitstring("010001100"); err != nil {
		t.Fatal(err)
	}
}
