# Task: Implement a Texas Hold'em Win Probability Backend in Go

Develop a complete, tested Go backend for calculating Texas Hold'em win probabilities.

## 1. Initial instructions

- Create a clean Go project structure.
- Avoid unnecessary dependencies, abstractions and files.
- Implement incrementally and run tests after each major component.
- Do not stop at scaffolding: deliver a working implementation.

## 2. Architecture

Use idiomatic Go with object-oriented design principles:

- `Card`: rank and suit.
- `Deck`: 52-card deck, shuffling and drawing without replacement.
- `HandValue`: comparable hand category and five tie-breaker values.
- `HandEvaluator`: interface for evaluating five-card hands.
- `MatrixEvaluator`: matrix-based implementation.
- `StandardEvaluator`: completely independent implementation without matrix logic.
- `Simulator`: Monte Carlo simulation and configuration.

Both evaluators must implement the same interface and produce identical results for every valid five-card hand.

## 3. Hand evaluation

Implement all standard poker categories, ordered from weakest to strongest:

1. High Card
2. One Pair
3. Two Pair
4. Three of a Kind
5. Straight
6. Flush
7. Full House
8. Four of a Kind
9. Straight Flush

A Royal Flush is the highest possible Straight Flush.

Every hand evaluation must return:

- Its category.
- All five card ranks, ordered by their significance for tie-breaking.

Use a consistent comparable representation, e.g. a fixed-size five-element integer array. The ordering must be category-specific (e.g. Two Pair: higher pair, lower pair, kicker).

Handle the wheel straight (A-2-3-4-5) explicitly.

## 4. MatrixEvaluator

Implement the first evaluator exclusively using a temporary 4x13 matrix.

- Rows represent the four suits.
- Columns represent ranks 2 through Ace, in ascending order.
- Encode the five cards into the matrix.
- Calculate all four row sums and thirteen column sums.
- Concatenate them into two strings:
  - Four-character suit-count string.
  - Thirteen-character rank-count string.

Determine the hand category AND all five tie-breaker ranks exclusively from these two strings.

Examples of derived information:

- A row sum of 5 indicates a Flush.
- Five consecutive rank-presence values indicate a Straight.
- A row sum of 5 combined with a Straight indicates a Straight Flush.
- The Royal Flush corresponds to the rank pattern `0000000011111` in a 2-to-Ace column ordering.
- Rank multiplicities identify pairs, Two Pair, Three of a Kind, Full House and Four of a Kind.

For straight detection, normalize every positive rank count to `1` before searching for consecutive sequences. Handle the wheel separately.

Important:

- The matrix must be sufficient to derive the complete hand evaluation.
- Do not use the original card slice for additional evaluation after constructing the matrix.
- Do not persist the matrix.
- Discard it immediately after evaluation.

## 5. StandardEvaluator

Implement a completely independent evaluator without matrices or matrix-derived strings.

Use conventional rank-frequency counting, sorting and suit checks.

It must produce exactly the same `HandValue` as `MatrixEvaluator` for every valid five-card hand.

## 6. Best five-card hand

At showdown, each player has seven cards (two private cards and five community cards).

Enumerate all 21 possible five-card combinations, evaluate each, and select the strongest `HandValue`.

Use the same procedure for every player.

## 7. Monte Carlo simulation

Implement a configurable Monte Carlo simulator.

Inputs:

- Exactly two private cards for the hero.
- Three, four or five known community cards.
- Total number of players, including the hero.

For every simulation:

1. Create a fresh deck.
2. Remove all known cards.
3. Randomly distribute two private cards to each opponent.
4. Draw the missing community cards.
5. Evaluate the best five-card hand of every player from their seven cards.
6. Determine the winner or winners.
7. Award the hero their fractional share of the pot.

Cards must always be drawn without replacement.

The simulation assumes all players reach showdown.

Calculate equity as the average fractional pot share across all iterations. Split pots must therefore be counted proportionally.

## 8. Public API and configuration

Provide the following public API:

`CalcWinProb(playerCards []Card, openCards []Card, numPlayers int, config ...SimulationConfig) (float64, error)`

Requirements:

- Return a probability between 0 and 1.
- `numPlayers` includes the hero.
- Support three to five community cards.
- Provide a sensible default of 100,000 simulations.
- Allow the iteration count to be configured.
- Allow an optional fixed random seed for reproducible simulations.
- Use an independent random generator per simulation instance.
- Validate inputs, including duplicate cards, invalid card values and invalid player counts.

Use idiomatic Go error handling.

## 9. Testing

Implement comprehensive tests:

**Hand evaluation**

- All nine categories.
- All relevant tie-breaker scenarios.
- Wheel straight.
- Royal Flush.
- Hands with identical categories and different kickers.
- Split-pot situations.

**Matrix and standard evaluator**

- Compare both evaluators across all valid five-card hands or, if exhaustive testing is impractical, a large representative set.
- Include boundary cases for every category.

**Simulation**

- Preflop, flop, turn and river.
- Different player counts.
- Split pots.
- Reproducibility with fixed seeds.
- Input validation.
- Probability always within [0,1].

Add benchmarks comparing both evaluators.

## 10. Quality requirements

- Follow standard Go conventions and formatting.
- Keep responsibilities clearly separated.
- Avoid unnecessary allocations in performance-critical code.
- Document exported types and functions.
- Ensure all tests pass with `go test ./...`.
- Run `go vet ./...`.
- Provide benchmarks using Go's standard benchmarking framework.

## 11. Completion report

After implementation, provide a concise report containing:

- Implemented components and project structure.
- API usage example.
- Test results.
- Benchmark results for both evaluators.
- Any remaining limitations or assumptions.

Prioritize correctness, reproducibility, maintainability and performance.
