# Texas Hold'em Win Probability

This Go project estimates a player's Texas Hold'em equity using Monte Carlo
simulation. Run commands below from the project root.

## Backend structure

The poker logic is implemented in the `poker/` package:

- `card.go` defines cards, suits and card validation.
- `deck.go` implements the 52-card deck, shuffling and drawing without
  replacement.
- `hand.go` defines hand categories, comparable hand values and the
  `HandEvaluator` interface.
- `matrix.go` implements `MatrixEvaluator`, which evaluates five-card hands
  from a temporary suit-by-rank matrix.
- `standard.go` implements the independent `StandardEvaluator`, using rank
  frequencies and suit checks.
- `best.go` evaluates all 21 five-card combinations of a seven-card hand.
- `simulator.go` implements configurable Monte Carlo simulations, including
  fractional shares for split pots.
- `api.go` provides the `CalcWinProb` convenience function.
- `hand_test.go` contains the poker unit tests and evaluator benchmarks.

The `cmd/poker/` package contains the console application's `main` function.
It parses command-line options and card notation, selects an evaluator and
prints the estimated equity.

## Console application

Run the application with:

```powershell
go run ./cmd/poker
```

By default, it estimates equity for `As Ah` against a three-card board of
`2c 7d 9h`, with six players and 100,000 simulation iterations.

Cards are written as rank plus suit, separated by spaces:

- Ranks: `2`–`9`, `T` (10), `J`, `Q`, `K`, `A`
- Suits: `c` (clubs), `d` (diamonds), `h` (hearts), `s` (spades)

Example:

```powershell
go run ./cmd/poker `
  -hero "As Ah" `
  -board "2c 7d 9h Ts" `
  -players 6 `
  -iterations 50000 `
  -evaluator standard `
  -seed 42
```

Available options:

| Option | Default | Description |
| --- | --- | --- |
| `-hero` | `As Ah` | Exactly two private cards for the hero |
| `-board` | `2c 7d 9h` | Three to five known community cards |
| `-players` | `6` | Total number of players, including the hero |
| `-iterations` | `100000` | Number of Monte Carlo iterations |
| `-evaluator` | `matrix` | Hand evaluator: `matrix` or `standard` |
| `-seed` | random | Non-negative seed for reproducible results; negative values use a random seed |

The reported equity is the estimated average share of the pot, so a split pot
contributes a fractional share.

## Tests and benchmarks

Run all tests and static checks:

```powershell
go test ./...
go vet ./...
```

Run the evaluator benchmarks:

```powershell
go test ./poker -run '^$' -bench 'Benchmark(Matrix|Standard)Evaluator' -benchmem
```
