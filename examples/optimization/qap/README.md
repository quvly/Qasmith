# Three-facility QAP example

[problem.json](problem.json) is a small symmetric quadratic assignment problem. Facility `i` is assigned to location `pi(i)` and the objective is `sum A[i][j] * B[pi(i)][pi(j)]`. Its unique optimum is objective 30 at permutation `[1, 2, 0]` (zero-based).

```sh
go build ./cmd/qasmith
problem=examples/optimization/qap/problem.json
./qasmith qap inspect "$problem"
./qasmith qap solve-classical "$problem"
./qasmith qap qubo "$problem" -o examples/optimization/qap/generated/qap.qubo.json
./qasmith qap compile "$problem" --layers 1 --gammas 0.4 --betas 0.3 -o examples/optimization/qap/generated/initial.qasm
./qasmith qap run "$problem" --layers 1 --gammas 0.4 --betas 0.3 --shots 1000 --seed 42 --exact
./qasmith qap optimize "$problem" --layers 1 --max-evals 200 --restarts 3 --shots 1000 --seed 42 -o examples/optimization/qap/generated/optimized.qasm
```

The QAPLIB reader accepts a raw `.dat` file in place of the JSON example: `qasmith qap inspect nug12.dat`. QAPLIB solutions use one-based permutations; Qasmith reports zero-based permutations.

This first integration is a penalty-QUBO baseline. The QUBO has 9 variables here and 16 for a four-facility problem, the local simulator limit. Feasible permutations are only `n! / 2^(n^2)` of all bitstrings before QAOA: 0.0366% for four facilities. The X mixer therefore produces mainly infeasible assignments at shallow depth. The decoder reports them honestly; this example is not a demonstration of quantum advantage.

See the [QAP model and API guide](../../../docs/optimization/qap.md).
