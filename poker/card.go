package poker

import "fmt"

// Suit identifies one of the four card suits.
type Suit uint8

const (
	Clubs Suit = iota
	Diamonds
	Hearts
	Spades
)

// Card represents a card with a rank and suit.
// Ranks use the conventional values: 2 through 14, where 14 is Ace.
type Card struct {
	Rank int
	Suit Suit
}

func (c Card) String() string {
	var rank string
	switch c.Rank {
	case 11:
		rank = "J"
	case 12:
		rank = "Q"
	case 13:
		rank = "K"
	case 14:
		rank = "A"
	default:
		rank = fmt.Sprintf("%d", c.Rank)
	}
	return rank + []string{"c", "d", "h", "s"}[c.Suit]
}

func validateCard(c Card) error {
	if c.Rank < 2 || c.Rank > 14 {
		return fmt.Errorf("invalid card rank %d", c.Rank)
	}
	if c.Suit > Spades {
		return fmt.Errorf("invalid card suit %d", c.Suit)
	}
	return nil
}

func validateUniqueCards(cards []Card) error {
	seen := make(map[Card]struct{}, len(cards))
	for _, c := range cards {
		if err := validateCard(c); err != nil {
			return err
		}
		if _, ok := seen[c]; ok {
			return fmt.Errorf("duplicate card: %s", c)
		}
		seen[c] = struct{}{}
	}
	return nil
}
