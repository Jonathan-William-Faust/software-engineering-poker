package poker

import (
	"fmt"
	"math/rand"
	"testing"
)

func c(rank int, suit Suit) Card {
	return Card{Rank: rank, Suit: suit}
}

func TestAllHandCategories(t *testing.T) {
	tests := []struct {
		name     string
		cards    []Card
		category HandCategory
	}{
		{"high card", []Card{c(14, Spades), c(11, Hearts), c(9, Diamonds), c(7, Clubs), c(3, Spades)}, HighCard},
		{"one pair", []Card{c(10, Spades), c(10, Hearts), c(14, Clubs), c(6, Diamonds), c(2, Spades)}, OnePair},
		{"two pair", []Card{c(10, Spades), c(10, Hearts), c(7, Clubs), c(7, Diamonds), c(2, Spades)}, TwoPair},
		{"three", []Card{c(8, Spades), c(8, Hearts), c(8, Clubs), c(14, Diamonds), c(2, Spades)}, ThreeOfAKind},
		{"straight", []Card{c(9, Spades), c(10, Hearts), c(11, Clubs), c(12, Diamonds), c(13, Spades)}, Straight},
		{"wheel", []Card{c(14, Spades), c(2, Hearts), c(3, Clubs), c(4, Diamonds), c(5, Spades)}, Straight},
		{"flush", []Card{c(14, Hearts), c(11, Hearts), c(8, Hearts), c(5, Hearts), c(2, Hearts)}, Flush},
		{"full house", []Card{c(9, Spades), c(9, Hearts), c(9, Clubs), c(4, Diamonds), c(4, Spades)}, FullHouse},
		{"four", []Card{c(6, Spades), c(6, Hearts), c(6, Clubs), c(6, Diamonds), c(14, Spades)}, FourOfAKind},
		{"straight flush", []Card{c(5, Clubs), c(6, Clubs), c(7, Clubs), c(8, Clubs), c(9, Clubs)}, StraightFlush},
		{"royal flush", []Card{c(10, Spades), c(11, Spades), c(12, Spades), c(13, Spades), c(14, Spades)}, StraightFlush},
	}
	matrix := NewMatrixEvaluator()
	standard := NewStandardEvaluator()
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mv, err := matrix.Evaluate(test.cards)
			if err != nil {
				t.Fatal(err)
			}
			sv, err := standard.Evaluate(test.cards)
			if err != nil {
				t.Fatal(err)
			}
			if mv.Category != test.category {
				t.Fatalf("category = %v, want %v", mv.Category, test.category)
			}
			if mv != sv {
				t.Fatalf("evaluators differ: matrix=%v standard=%v", mv, sv)
			}
		})
	}
}

func TestWheelAndRoyalTieBreakers(t *testing.T) {
	matrix := NewMatrixEvaluator()
	wheel, _ := matrix.Evaluate([]Card{c(14, Spades), c(2, Hearts), c(3, Clubs), c(4, Diamonds), c(5, Spades)})
	if wheel.Tiebreakers != [5]int{5, 0, 0, 0, 0} {
		t.Fatalf("wheel tie-breaker = %v", wheel.Tiebreakers)
	}
	royal, _ := matrix.Evaluate([]Card{c(10, Spades), c(11, Spades), c(12, Spades), c(13, Spades), c(14, Spades)})
	if royal.Tiebreakers != [5]int{14, 0, 0, 0, 0} {
		t.Fatalf("royal tie-breaker = %v", royal.Tiebreakers)
	}
}

func TestTieBreakers(t *testing.T) {
	evaluator := NewStandardEvaluator()
	handA, _ := evaluator.Evaluate([]Card{c(10, Spades), c(10, Hearts), c(14, Clubs), c(6, Diamonds), c(2, Spades)})
	handB, _ := evaluator.Evaluate([]Card{c(10, Spades), c(10, Hearts), c(13, Clubs), c(6, Diamonds), c(2, Spades)})
	if !handA.Stronger(handB) {
		t.Fatal("ace kicker pair should beat king kicker pair")
	}

	twoA, _ := evaluator.Evaluate([]Card{c(10, Spades), c(10, Hearts), c(7, Clubs), c(7, Diamonds), c(14, Spades)})
	twoB, _ := evaluator.Evaluate([]Card{c(10, Spades), c(10, Hearts), c(7, Clubs), c(7, Diamonds), c(13, Spades)})
	if !twoA.Stronger(twoB) {
		t.Fatal("higher two-pair kicker should win")
	}
}

func TestRepresentativeEvaluatorAgreement(t *testing.T) {
	deck := NewDeck()
	rng := rand.New(rand.NewSource(2026))
	matrix := NewMatrixEvaluator()
	standard := NewStandardEvaluator()
	cardsInDeck := make([]Card, 0, 52)
	deck.Shuffle(rng)
	for deck.Remaining() > 0 {
		card, err := deck.Draw()
		if err != nil {
			t.Fatal(err)
		}
		cardsInDeck = append(cardsInDeck, card)
	}
	for i := 0; i < 5000; i++ {
		cards := append([]Card(nil), cardsInDeck...)
		rng.Shuffle(len(cards), func(a, b int) { cards[a], cards[b] = cards[b], cards[a] })
		mv, err := matrix.Evaluate(cards[:5])
		if err != nil {
			t.Fatal(err)
		}
		sv, err := standard.Evaluate(cards[:5])
		if err != nil {
			t.Fatal(err)
		}
		if mv != sv {
			t.Fatalf("sample %d differs: matrix=%v standard=%v cards=%v", i, mv, sv, cards[:5])
		}
	}
}

func TestBestFiveCardHand(t *testing.T) {
	seven := []Card{
		c(14, Hearts), c(14, Diamonds),
		c(14, Clubs), c(13, Spades),
		c(9, Hearts), c(9, Clubs), c(2, Diamonds),
	}
	value, err := BestFiveCardHand(seven, NewMatrixEvaluator())
	if err != nil {
		t.Fatal(err)
	}
	if value.Category != FullHouse {
		t.Fatalf("best hand category = %v, want full house", value.Category)
	}
}

func TestSimulationReproducibleAndValid(t *testing.T) {
	hero := []Card{c(14, Spades), c(14, Hearts)}
	open := []Card{c(2, Clubs), c(7, Diamonds), c(9, Hearts)}
	seed := int64(12345)
	config := SimulationConfig{Iterations: 2000, RandomSeed: &seed}
	a, err := CalcWinProb(hero, open, 6, config)
	if err != nil {
		t.Fatal(err)
	}
	b, err := CalcWinProb(hero, open, 6, config)
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Fatalf("fixed seed produced different results: %f != %f", a, b)
	}
	if a < 0 || a > 1 {
		t.Fatalf("probability outside range: %f", a)
	}
}

func TestSimulationInputValidation(t *testing.T) {
	tests := []struct {
		name string
		hero []Card
		open []Card
		n    int
	}{
		{"hero size", []Card{c(14, Spades)}, []Card{c(2, Clubs), c(3, Clubs), c(4, Clubs)}, 2},
		{"open size", []Card{c(14, Spades), c(13, Spades)}, []Card{c(2, Clubs), c(3, Clubs)}, 2},
		{"player count", []Card{c(14, Spades), c(13, Spades)}, []Card{c(2, Clubs), c(3, Clubs), c(4, Clubs)}, 1},
		{"duplicate", []Card{c(14, Spades), c(14, Hearts)}, []Card{c(14, Spades), c(3, Clubs), c(4, Clubs)}, 2},
		{"invalid rank", []Card{c(15, Spades), c(13, Spades)}, []Card{c(2, Clubs), c(3, Clubs), c(4, Clubs)}, 2},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := CalcWinProb(test.hero, test.open, test.n, SimulationConfig{Iterations: 10}); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestSplitPotFraction(t *testing.T) {
	// A board and hole cards that force a board-only tie in a two-player river.
	hero := []Card{c(2, Hearts), c(3, Hearts)}
	open := []Card{
		c(14, Clubs), c(13, Diamonds), c(12, Spades),
		c(11, Hearts), c(10, Clubs),
	}
	got, err := CalcWinProb(hero, open, 2, SimulationConfig{Iterations: 100, Seed: 7})
	if err != nil {
		t.Fatal(err)
	}
	if got != 0.5 {
		t.Fatalf("board royal-straight tie share = %f, want 0.5", got)
	}
}

func BenchmarkMatrixEvaluator(b *testing.B) {
	cards := []Card{c(14, Spades), c(13, Spades), c(12, Spades), c(11, Spades), c(10, Spades)}
	e := NewMatrixEvaluator()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = e.Evaluate(cards)
	}
}

func BenchmarkStandardEvaluator(b *testing.B) {
	cards := []Card{c(14, Spades), c(13, Spades), c(12, Spades), c(11, Spades), c(10, Spades)}
	e := NewStandardEvaluator()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = e.Evaluate(cards)
	}
}

func ExampleCalcWinProb() {
	hero := []Card{c(14, Spades), c(14, Hearts)}
	flop := []Card{c(2, Clubs), c(7, Diamonds), c(9, Hearts)}
	equity, err := CalcWinProb(hero, flop, 2, SimulationConfig{Iterations: 1000, Seed: 42})
	fmt.Println(equity >= 0 && equity <= 1, err)
	// Output: true <nil>
}
