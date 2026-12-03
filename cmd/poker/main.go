package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"pokerwinprob/poker"
)

func main() {
	heroInput := flag.String("hero", "As Ah", "two private cards, e.g. \"As Ah\"")
	boardInput := flag.String("board", "2c 7d 9h", "3 to 5 community cards, e.g. \"2c 7d 9h\"")
	players := flag.Int("players", 6, "number of players, including the hero")
	iterations := flag.Int("iterations", poker.DefaultIterations, "number of Monte Carlo iterations")
	evaluatorName := flag.String("evaluator", "matrix", "hand evaluator: matrix or standard")
	seed := flag.Int64("seed", -1, "random seed; omit or use a negative value for a random seed")
	flag.Parse()

	hero, err := parseCards(*heroInput)
	if err != nil {
		fail("invalid -hero: %v", err)
	}
	board, err := parseCards(*boardInput)
	if err != nil {
		fail("invalid -board: %v", err)
	}
	evaluator, err := selectEvaluator(*evaluatorName)
	if err != nil {
		fail("%v", err)
	}

	config := poker.SimulationConfig{Iterations: *iterations}
	if *seed >= 0 {
		config.RandomSeed = seed
	}
	simulator := poker.NewSimulator(config)
	simulator.SetEvaluator(evaluator)
	probability, err := simulator.Simulate(hero, board, *players)
	if err != nil {
		fail("simulation failed: %v", err)
	}

	fmt.Printf("Estimated equity: %.2f%%\n", probability*100)
}

func selectEvaluator(name string) (poker.HandEvaluator, error) {
	switch strings.ToLower(name) {
	case "matrix":
		return poker.NewMatrixEvaluator(), nil
	case "standard":
		return poker.NewStandardEvaluator(), nil
	default:
		return nil, fmt.Errorf("unknown evaluator %q: choose matrix or standard", name)
	}
}

func parseCards(input string) ([]poker.Card, error) {
	fields := strings.Fields(input)
	cards := make([]poker.Card, 0, len(fields))
	for _, field := range fields {
		if len(field) != 2 {
			return nil, fmt.Errorf("card %q must have two characters, e.g. As or 9d", field)
		}

		rank, err := parseRank(field[0])
		if err != nil {
			return nil, fmt.Errorf("card %q: %w", field, err)
		}
		suit, err := parseSuit(field[1])
		if err != nil {
			return nil, fmt.Errorf("card %q: %w", field, err)
		}
		cards = append(cards, poker.Card{Rank: rank, Suit: suit})
	}
	return cards, nil
}

func parseRank(value byte) (int, error) {
	switch strings.ToUpper(string(value)) {
	case "2", "3", "4", "5", "6", "7", "8", "9":
		return strconv.Atoi(string(value))
	case "T":
		return 10, nil
	case "J":
		return 11, nil
	case "Q":
		return 12, nil
	case "K":
		return 13, nil
	case "A":
		return 14, nil
	default:
		return 0, fmt.Errorf("invalid rank %q", value)
	}
}

func parseSuit(value byte) (poker.Suit, error) {
	switch strings.ToLower(string(value)) {
	case "c":
		return poker.Clubs, nil
	case "d":
		return poker.Diamonds, nil
	case "h":
		return poker.Hearts, nil
	case "s":
		return poker.Spades, nil
	default:
		return 0, fmt.Errorf("invalid suit %q (use c, d, h or s)", value)
	}
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(2)
}
