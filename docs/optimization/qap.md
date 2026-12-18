# Quadratic assignment problems

The public `pkg/optimization/qap` package accepts two equal-sized square matrices with at least two facilities. All entries must be finite; entries may be negative, non-symmetric, or nonzero on the diagonal. Given flows $A$ and placement distances $B$, the problem is

$$\min_{\pi\in S_n}\sum_{i,j=1}^{n} A_{ij}B_{\pi(i),\pi(j)}.$$

JSON inputs use `qasmith.qap.v1` with `flows`, `distances`, and an optional `name`. The CLI also reads the whitespace-separated QAPLIB `.dat` format: size `n`, the `n` by `n` flow matrix, then the `n` by `n` distance matrix. `qap.ParseQAPLIB` and `qap.ParseQAPLIBSolution` expose the same formats to Go callers. QAPLIB solution permutations are converted from one-based to zero-based indexing.

## Encoding and penalty

Call `qap.New(flows, distances)` or decode a JSON document into `qap.Problem`. `problem.Encoding()` uses facility-major variables: `Index(facility, location)` is `facility*n + location`. The objective adds $A_{ij}B_{kl}$ to the interaction between $x_{ik}$ and $x_{jl}$ for every index pair. Two families of generic exactly-one penalties require every facility to be used once and every location to be occupied once.

`qap.ToQUBO(problem, options)` returns the sparse model and encoding. Let $M$ be the largest absolute product of a flow and a distance, as reported by `MaxProduct()`. The automatic penalty is the greater of 1 and $2(n^4+n^2)M$. Every binary assignment has an objective between $-n^4M$ and $n^4M$, while a feasible permutation has objective at most $n^2M$ in absolute value. Any infeasible assignment has at least one unit of total squared constraint violation, so its penalty contribution is at least $2(n^4+n^2)M$ and separates it from every feasible permutation. The encoder rejects automatic penalties whose intermediate values would overflow Float64. Custom positive finite penalties can make the lowest-energy QUBO assignment infeasible, as in the other encoders.

This is a **penalty-QUBO baseline**. It is not a permutation-preserving mixer: the generic X mixer can generate infeasible assignments, and the decoder reports them without repair. A constraint-native permutation mixer is a research direction, not part of this implementation.

## Execution and interpretation

Use `qap.Prepare` to retain the QUBO, encoding, penalty, and generic QAOA problem. `app.QAOA().Build` and `Export` use the standard typed IR and backend. `app.Run` decodes sampled outcomes and can compute the exact expectation. `app.Optimize` delegates parameter search to the existing QAOA engine; its objective is expected energy including penalties.

`problem.Decode` and `DecodeBitstring` validate both one-hot constraint families. A feasible assignment returns a facility-to-location `Permutation` and its original `Cost`. `problem.Cost` independently validates and evaluates an explicit permutation. Infeasible assignments return `Violation` records and no permutation. For an invalid decoding, no cost should be inferred from `Decoded.Cost`.

Report metrics separate sampled expected QUBO energy, the best observed QUBO assignment, the best feasible permutation, and the optional independent classical optimum. `OptimalPermutationSamples` counts all feasible samples at the optimal objective, including ties. Report rates use all shots as the denominator.

## Limits

The encoding uses $n^2$ variables and up to $n^4$ dense objective terms before combining. The default encoding cap is 256 variables ($n\le16$). Callers may raise `EncodeOptions.MaxVariables`; the generic circuit builder applies its own qubit and gate limits. Because the local statevector simulator supports at most 16 qubits, `qasmith qap run` can sample at most the four-facility QUBO (16 variables). A five-facility QUBO has 25 variables and can still be exported within the circuit limits. QAPLIB instances larger than this can be inspected and encoded subject to the configured limits, but are not local simulation targets.

The independent permutation solver enumerates $n!$ assignments. It defaults to at most eight facilities and has an explicit ceiling of ten. It reports the number of tied optimal permutations and chooses the lexicographically first permutation. QAOA parameter search is bounded and heuristic.

## Smith integration and example

`std/optimization/qap` exports `qap(flows, distances)`, returning the same `OptimizationProblem` used by `qaoa`:

```smith
import { qap } from "std/optimization/qap";
import { qaoa } from "std/optimization/qaoa";

fn main() -> MeasuredResult {
    let flows = [[0,4,1],[4,0,2],[1,2,0]];
    let costs = [[0,5,3],[5,0,1],[3,1,0]];
    return qaoa(qap(flows, costs), [0.4], [0.3]);
}
```

See the [three-facility example](../../examples/optimization/qap/README.md) for all six CLI commands.
