package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestQAPCLI(t *testing.T) {
	const source = `{"schema":"qasmith.qap.v1","name":"cli-example","flows":[[0,4,1],[4,0,2],[1,2,0]],"distances":[[0,5,3],[5,0,1],[3,1,0]]}`
	dir := t.TempDir()
	path := filepath.Join(dir, "problem.json")
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) (int, string, string) {
		t.Helper()
		var out, stderr bytes.Buffer
		code := RunContext(context.Background(), args, &out, &stderr)
		return code, out.String(), stderr.String()
	}
	code, out, stderr := run("qap", "inspect", path)
	if code != 0 || !strings.Contains(out, "Size: 3") || !strings.Contains(out, "QUBO variables: 9") {
		t.Fatalf("inspect code=%d out=%q stderr=%q", code, out, stderr)
	}
	code, out, stderr = run("qap", "solve-classical", path)
	if code != 0 || !strings.Contains(out, "Classical optimal objective: 30") ||
		!strings.Contains(out, "Optimal permutations: 1") {
		t.Fatalf("classical code=%d out=%q stderr=%q", code, out, stderr)
	}
	code, out, stderr = run("qap", "run", path, "--layers", "1", "--gammas", "0.4", "--betas", "0.3", "--shots", "100", "--seed", "42")
	if code != 0 || !strings.Contains(out, "Qubits: 9") || !strings.Contains(out, "Classical optimal objective: 30") {
		t.Fatalf("run code=%d out=%q stderr=%q", code, out, stderr)
	}
	plain := filepath.Join(dir, "problem.dat")
	if err := os.WriteFile(plain, []byte("3\n0 4 1\n4 0 2\n1 2 0\n0 5 3\n5 0 1\n3 1 0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, stderr = run("qap", "inspect", plain)
	if code != 0 || !strings.Contains(out, "Size: 3") || !strings.Contains(out, "QUBO variables: 9") {
		t.Fatalf("QAPLIB inspect code=%d out=%q stderr=%q", code, out, stderr)
	}
	code, _, _ = run("qap", "inspect", filepath.Join(dir, "missing.json"))
	if code != 1 {
		t.Fatalf("missing file exit code %d", code)
	}
}
