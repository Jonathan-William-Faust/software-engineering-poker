package poker

import "sort"

// StandardEvaluator uses rank frequencies and suit checks.
type StandardEvaluator struct{}

func NewStandardEvaluator() *StandardEvaluator {
	return &StandardEvaluator{}
}

func (e *StandardEvaluator) Evaluate(cards []Card) (HandValue, error) {
	if err := validateFiveCards(cards); err != nil {
		return HandValue{}, err
	}

	freq := [15]int{}
	suits := [5]int{}
	ranks := make([]int, 5)
	for i, card := range cards {
		freq[card.Rank]++
		suits[card.Suit]++
		ranks[i] = card.Rank
	}
	sort.Sort(sort.Reverse(sort.IntSlice(ranks)))

	flush := false
	for _, count := range suits {
		if count == 5 {
			flush = true
		}
	}

	presence := [15]bool{}
	for _, rank := range ranks {
		presence[rank] = true
	}
	straightHigh := 0
	for high := 14; high >= 5; high-- {
		ok := true
		for rank := high; rank > high-5; rank-- {
			if !presence[rank] {
				ok = false
			}
		}
		if ok {
			straightHigh = high
			break
		}
	}
	if presence[14] && presence[2] && presence[3] && presence[4] && presence[5] {
		straightHigh = 5
	}

	counts := [6][]int{}
	for rank := 2; rank <= 14; rank++ {
		n := freq[rank]
		if n > 0 {
			counts[n] = append(counts[n], rank)
		}
	}

	if straightHigh != 0 && flush {
		return makeHandValue(StraightFlush, straightHigh), nil
	}
	if len(counts[4]) == 1 {
		quad := counts[4][0]
		kicker := highestRankExcept(freq, quad)
		return makeHandValue(FourOfAKind, quad, kicker), nil
	}
	if len(counts[3]) == 1 && len(counts[2]) == 1 {
		return makeHandValue(FullHouse, counts[3][0], counts[2][0]), nil
	}
	if flush {
		var tie [5]int
		copy(tie[:], ranks)
		return makeHandValue(Flush, tie[0], tie[1], tie[2], tie[3], tie[4]), nil
	}
	if straightHigh != 0 {
		return makeHandValue(Straight, straightHigh), nil
	}
	if len(counts[3]) == 1 {
		trip := counts[3][0]
		kickers := rankExcludingDesc(freq, trip)
		return makeHandValue(ThreeOfAKind, trip, kickers[0], kickers[1]), nil
	}
	if len(counts[2]) == 2 {
		pairHigh := counts[2][1]
		pairLow := counts[2][0]
		kicker := highestRankExcept(freq, pairHigh, pairLow)
		return makeHandValue(TwoPair, pairHigh, pairLow, kicker), nil
	}
	if len(counts[2]) == 1 {
		pair := counts[2][0]
		kickers := rankExcludingDesc(freq, pair)
		return makeHandValue(OnePair, pair, kickers[0], kickers[1], kickers[2]), nil
	}
	return makeHandValue(HighCard, ranks[0], ranks[1], ranks[2], ranks[3], ranks[4]), nil
}

func highestRankExcept(freq [15]int, excluded ...int) int {
	ex := make(map[int]bool, len(excluded))
	for _, rank := range excluded {
		ex[rank] = true
	}
	for rank := 14; rank >= 2; rank-- {
		if freq[rank] > 0 && !ex[rank] {
			return rank
		}
	}
	return 0
}

func rankExcludingDesc(freq [15]int, excluded int) []int {
	result := make([]int, 0, 3)
	for rank := 14; rank >= 2; rank-- {
		if rank != excluded && freq[rank] > 0 {
			result = append(result, rank)
		}
	}
	return result
}
