package poker

import "fmt"

// BestFiveCardHand evaluates all five-card combinations of seven or fewer
// cards and returns the strongest hand.
func BestFiveCardHand(cards []Card, evaluator HandEvaluator) (HandValue, error) {
	if len(cards) != 7 {
		return HandValue{}, fmt.Errorf("best-five-card evaluation requires exactly 7 cards, got %d", len(cards))
	}
	if err := validateUniqueCards(cards); err != nil {
		return HandValue{}, err
	}
	if evaluator == nil {
		return HandValue{}, fmt.Errorf("hand evaluator is nil")
	}

	var best HandValue
	found := false
	selected := make([]Card, 5)
	for a := 0; a < 3; a++ {
		for b := a + 1; b < 4; b++ {
			for c := b + 1; c < 5; c++ {
				for d := c + 1; d < 6; d++ {
					for e := d + 1; e < 7; e++ {
						selected[0], selected[1], selected[2] = cards[a], cards[b], cards[c]
						selected[3], selected[4] = cards[d], cards[e]
						value, err := evaluator.Evaluate(selected)
						if err != nil {
							return HandValue{}, err
						}
						if !found || value.Stronger(best) {
							best = value
							found = true
						}
					}
				}
			}
		}
	}
	return best, nil
}
