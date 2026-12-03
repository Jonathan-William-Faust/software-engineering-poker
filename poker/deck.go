package poker

import (
	"fmt"
	"math/rand"
)

// Deck is a 52-card deck that can be shuffled and drawn without replacement.
type Deck struct {
	cards []Card
	rng   *rand.Rand
}

// NewDeck creates an unshuffled deck.
func NewDeck(seeds ...int64) *Deck {
	cards := make([]Card, 0, 52)
	for suit := Clubs; suit <= Spades; suit++ {
		for rank := 2; rank <= 14; rank++ {
			cards = append(cards, Card{Rank: rank, Suit: suit})
		}
	}
	seed := int64(1)
	if len(seeds) > 0 {
		seed = seeds[0]
	}
	return &Deck{cards: cards, rng: rand.New(rand.NewSource(seed))}
}

// Shuffle randomizes the deck.
func (d *Deck) Shuffle(rngs ...*rand.Rand) {
	rng := d.rng
	if len(rngs) > 0 && rngs[0] != nil {
		rng = rngs[0]
	}
	d.rng = rng
	rng.Shuffle(len(d.cards), func(i, j int) {
		d.cards[i], d.cards[j] = d.cards[j], d.cards[i]
	})
}

// Draw removes and returns the top card.
func (d *Deck) Draw() (Card, error) {
	if len(d.cards) == 0 {
		return Card{}, fmt.Errorf("cannot draw from an empty deck")
	}
	card := d.cards[len(d.cards)-1]
	d.cards = d.cards[:len(d.cards)-1]
	return card, nil
}

// Remove removes a known card and reports whether it was present.
func (d *Deck) Remove(card Card) bool {
	for i := range d.cards {
		if d.cards[i] == card {
			d.cards = append(d.cards[:i], d.cards[i+1:]...)
			return true
		}
	}
	return false
}

// Remaining returns the number of cards left in the deck.
func (d *Deck) Remaining() int {
	return len(d.cards)
}
