package qap

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// ParseQAPLIB parses the whitespace-separated QAPLIB data format: the size n,
// followed by the n by n flow matrix and then the n by n distance matrix.
func ParseQAPLIB(r io.Reader) (Problem, error) {
	s := bufio.NewScanner(r)
	s.Buffer(make([]byte, 64*1024), 16*1024*1024)
	fields, err := readAllFields(s)
	if err != nil {
		return Problem{}, err
	}
	if len(fields) == 0 {
		return Problem{}, fmt.Errorf("empty QAPLIB data")
	}
	n, err := strconv.Atoi(fields[0])
	if err != nil {
		return Problem{}, fmt.Errorf("QAPLIB size: %w", err)
	}
	if n < 2 {
		return Problem{}, fmt.Errorf("QAPLIB size must be at least 2")
	}
	if n > int(^uint(0)>>1)/n {
		return Problem{}, fmt.Errorf("QAPLIB size is too large")
	}
	need := 1 + 2*n*n
	if len(fields) < need {
		return Problem{}, fmt.Errorf("QAPLIB data needs %d numbers, got %d", need, len(fields))
	}
	if len(fields) > need {
		return Problem{}, fmt.Errorf("unexpected data after QAPLIB matrices")
	}
	readMatrix := func(offset int) ([][]float64, error) {
		matrix := make([][]float64, n)
		for i := range n {
			matrix[i] = make([]float64, n)
			for j := range n {
				value, err := strconv.ParseFloat(fields[offset+i*n+j], 64)
				if err != nil {
					return nil, fmt.Errorf("QAPLIB matrix value %d: %w", offset+i*n+j, err)
				}
				matrix[i][j] = value
			}
		}
		return matrix, nil
	}
	flows, err := readMatrix(1)
	if err != nil {
		return Problem{}, err
	}
	distances, err := readMatrix(1 + n*n)
	if err != nil {
		return Problem{}, err
	}
	return New(flows, distances)
}

// QAPLIBSolution is a best-known permutation and objective value from a QAPLIB
// .sln file. Permutation is converted from QAPLIB's one-based indexing to
// Qasmith's zero-based indexing.
type QAPLIBSolution struct {
	Size        int
	Value       float64
	Permutation []int
}

// ParseQAPLIBSolution parses a QAPLIB solution record: n, objective, and n
// one-based assignment values.
func ParseQAPLIBSolution(r io.Reader) (QAPLIBSolution, error) {
	values, err := readAllFields(bufio.NewScanner(r))
	if err != nil {
		return QAPLIBSolution{}, err
	}
	if len(values) < 2 {
		return QAPLIBSolution{}, fmt.Errorf("QAPLIB solution needs a size and objective")
	}
	n, err := strconv.Atoi(values[0])
	if err != nil {
		return QAPLIBSolution{}, fmt.Errorf("QAPLIB solution size: %w", err)
	}
	if n < 2 {
		return QAPLIBSolution{}, fmt.Errorf("QAPLIB solution size must be at least 2")
	}
	if len(values) != 2+n {
		return QAPLIBSolution{}, fmt.Errorf("QAPLIB solution needs %d numbers, got %d", 2+n, len(values))
	}
	value, err := strconv.ParseFloat(values[1], 64)
	if err != nil {
		return QAPLIBSolution{}, fmt.Errorf("QAPLIB solution objective: %w", err)
	}
	permutation := make([]int, n)
	seen := make([]bool, n)
	for i, field := range values[2:] {
		location, err := strconv.Atoi(field)
		if err != nil {
			return QAPLIBSolution{}, fmt.Errorf("QAPLIB solution permutation %d: %w", i, err)
		}
		if location < 1 || location > n {
			return QAPLIBSolution{}, fmt.Errorf("QAPLIB solution location %d is outside [1, %d]", location, n)
		}
		if seen[location-1] {
			return QAPLIBSolution{}, fmt.Errorf("QAPLIB solution repeats location %d", location)
		}
		seen[location-1] = true
		permutation[i] = location - 1
	}
	return QAPLIBSolution{Size: n, Value: value, Permutation: permutation}, nil
}

func readAllFields(s *bufio.Scanner) ([]string, error) {
	var values []string
	for s.Scan() {
		values = append(values, strings.Fields(s.Text())...)
	}
	return values, s.Err()
}
