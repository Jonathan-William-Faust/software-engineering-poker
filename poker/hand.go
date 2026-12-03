package poker

import "fmt"

// HandCategory identifies the category of a five-card poker hand.
type HandCategory uint8

const (
	HighCard HandCategory = iota + 1
	OnePair
	TwoPair
	ThreeOfAKind
	Straight
	Flush
	FullHouse
	FourOfAKind
	StraightFlush
)

func (c HandCategory) String() string {
	names := [...]string{"", "High Card", "One Pair", "Two Pair", "Three of a Kind", "Straight", "Flush", "Full House", "Four of a Kind", "Straight Flush"}
	if c >= HighCard && c <= StraightFlush {
		return names[c]
	}
	return "Invalid"
}

// HandValue is a comparable poker hand result.
// Tiebreakers contains ranks in category-significance order.
type HandValue struct {
	Category    HandCategory
	Tiebreakers [5]int
	Tiebreak    [5]int
}

func (h HandValue) String() string {
	return fmt.Sprintf("%s %v", h.Category, h.Tiebreakers)
}

func makeHandValue(category HandCategory, ranks ...int) HandValue {
	var value HandValue
	value.Category = category
	for i, rank := range ranks {
		if i == len(value.Tiebreakers) {
			break
		}
		value.Tiebreakers[i] = rank
		value.Tiebreak[i] = rank
	}
	return value
}

func (h HandValue) Stronger(other HandValue) bool {
	if h.Category != other.Category {
		return h.Category > other.Category
	}
	for i := range h.Tiebreakers {
		if h.Tiebreakers[i] != other.Tiebreakers[i] {
			return h.Tiebreakers[i] > other.Tiebreakers[i]
		}
	}
	return false
}

// HandEvaluator evaluates exactly five cards.
type HandEvaluator interface {
	Evaluate(cards []Card) (HandValue, error)
}

func validateFiveCards(cards []Card) error {
	if len(cards) != 5 {
		return fmt.Errorf("a five-card hand requires exactly 5 cards, got %d", len(cards))
	}
	return validateUniqueCards(cards)
}
