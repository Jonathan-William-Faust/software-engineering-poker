package poker

import "fmt"

// CalcWinProb calculates Texas Hold'em win probability for the hero.
// openCards may contain the flop, turn or river (3, 4 or 5 cards).
// numPlayers includes the hero.
func CalcWinProb(playerCards []Card, openCards []Card, numPlayers int, configs ...SimulationConfig) (float64, error) {
	config := SimulationConfig{}
	if len(configs) > 1 {
		return 0, fmt.Errorf("at most one SimulationConfig may be supplied")
	}
	if len(configs) == 1 {
		config = configs[0]
	}
	simulator := NewSimulator(config)
	return simulator.Simulate(playerCards, openCards, numPlayers)
}
