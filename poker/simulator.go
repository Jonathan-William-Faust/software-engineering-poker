package poker

import (
	"fmt"
	"math/rand"
	"time"
)

const DefaultIterations = 100000

// SimulationConfig controls the Monte Carlo simulation.
type SimulationConfig struct {
	Iterations int
	// Seed is used when nonzero. Use RandomSeed to explicitly fix zero as well.
	Seed int64
	// RandomSeed, when set, overrides Seed and allows a fixed seed of zero.
	RandomSeed *int64
}

// Simulator performs Monte Carlo Texas Hold'em equity simulations.
type Simulator struct {
	config    SimulationConfig
	evaluator HandEvaluator
}

// NewSimulator creates a simulator with the supplied configuration.
func NewSimulator(config SimulationConfig) *Simulator {
	return &Simulator{config: config, evaluator: &MatrixEvaluator{}}
}

// SetEvaluator replaces the evaluator used to evaluate showdowns.
func (s *Simulator) SetEvaluator(evaluator HandEvaluator) {
	s.evaluator = evaluator
}

// Simulate calculates the hero's average fractional pot share.
func (s *Simulator) Simulate(playerCards []Card, openCards []Card, numPlayers int) (float64, error) {
	if err := validateSimulationInput(playerCards, openCards, numPlayers); err != nil {
		return 0, err
	}
	iterations := s.config.Iterations
	if iterations == 0 {
		iterations = DefaultIterations
	}
	if iterations < 0 {
		return 0, fmt.Errorf("iteration count must be non-negative")
	}

	seed := time.Now().UnixNano()
	if s.config.RandomSeed != nil {
		seed = *s.config.RandomSeed
	} else if s.config.Seed != 0 {
		seed = s.config.Seed
	}
	rng := rand.New(rand.NewSource(seed))

	heroShare := 0.0
	for iteration := 0; iteration < iterations; iteration++ {
		deck := NewDeck()
		known := make([]Card, 0, len(playerCards)+len(openCards))
		known = append(known, playerCards...)
		known = append(known, openCards...)
		deck.Shuffle(rng)
		for _, card := range known {
			if !deck.Remove(card) {
				return 0, fmt.Errorf("known card %s is not available", card)
			}
		}

		opponentCards := make([][]Card, numPlayers-1)
		for i := range opponentCards {
			first, err := deck.Draw()
			if err != nil {
				return 0, err
			}
			second, err := deck.Draw()
			if err != nil {
				return 0, err
			}
			opponentCards[i] = []Card{first, second}
		}

		community := append([]Card(nil), openCards...)
		for len(community) < 5 {
			card, err := deck.Draw()
			if err != nil {
				return 0, err
			}
			community = append(community, card)
		}

		heroSeven := make([]Card, 7)
		copy(heroSeven, playerCards)
		copy(heroSeven[2:], community)
		heroValue, err := BestFiveCardHand(heroSeven, s.evaluator)
		if err != nil {
			return 0, err
		}

		// Evaluate every player together to count exact split-pot shares.
		players := make([]HandValue, numPlayers)
		players[0] = heroValue
		for i, private := range opponentCards {
			seven := make([]Card, 7)
			copy(seven, private)
			copy(seven[2:], community)
			value, err := BestFiveCardHand(seven, s.evaluator)
			if err != nil {
				return 0, err
			}
			players[i+1] = value
		}
		best := players[0]
		for i := 1; i < len(players); i++ {
			if players[i].Stronger(best) {
				best = players[i]
			}
		}
		winnerCount := 0
		heroWon := false
		for i, value := range players {
			if value.Category == best.Category && value.Tiebreakers == best.Tiebreakers {
				winnerCount++
				if i == 0 {
					heroWon = true
				}
			}
		}
		if heroWon {
			heroShare += 1.0 / float64(winnerCount)
		}
	}

	if iterations == 0 {
		return 0, nil
	}
	return heroShare / float64(iterations), nil
}

func validateSimulationInput(playerCards, openCards []Card, numPlayers int) error {
	if len(playerCards) != 2 {
		return fmt.Errorf("hero must have exactly 2 private cards")
	}
	if len(openCards) < 3 || len(openCards) > 5 {
		return fmt.Errorf("community cards must contain 3 to 5 cards")
	}
	if numPlayers < 2 {
		return fmt.Errorf("numPlayers must include the hero and be at least 2")
	}
	all := make([]Card, 0, len(playerCards)+len(openCards))
	all = append(all, playerCards...)
	all = append(all, openCards...)
	if err := validateUniqueCards(all); err != nil {
		return err
	}
	maxPlayers := (52 - 5) / 2
	if numPlayers > maxPlayers {
		return fmt.Errorf("numPlayers %d leaves too few cards for all private cards", numPlayers)
	}
	return nil
}
