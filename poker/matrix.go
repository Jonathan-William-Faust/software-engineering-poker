package poker

// MatrixEvaluator derives every result exclusively from a 4x13 matrix
// and its row/column count strings.
type MatrixEvaluator struct{}

func NewMatrixEvaluator() *MatrixEvaluator {
	return &MatrixEvaluator{}
}

func (e *MatrixEvaluator) Evaluate(cards []Card) (HandValue, error) {
	if err := validateFiveCards(cards); err != nil {
		return HandValue{}, err
	}

	matrix := [4][13]int{}
	for _, card := range cards {
		matrix[card.Suit][card.Rank-2] = 1
	}

	suitCount := make([]byte, 4)
	rankCount := make([]byte, 13)
	for row := 0; row < 4; row++ {
		sum := 0
		for column := 0; column < 13; column++ {
			sum += matrix[row][column]
		}
		suitCount[row] = byte('0' + sum)
	}
	for column := 0; column < 13; column++ {
		sum := 0
		for row := 0; row < 4; row++ {
			sum += matrix[row][column]
		}
		rankCount[column] = byte('0' + sum)
	}

	suits := string(suitCount)
	ranks := string(rankCount)

	flush := false
	for i := 0; i < len(suits); i++ {
		if suits[i] == '5' {
			flush = true
		}
	}

	presence := [15]bool{}
	count := [15]int{}
	for column := 0; column < 13; column++ {
		rank := column + 2
		n := int(ranks[column] - '0')
		count[rank] = n
		presence[rank] = n > 0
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

	straight := straightHigh != 0
	if straight && flush {
		return makeHandValue(StraightFlush, straightHigh), nil
	}

	four, trips, pairs := make([]int, 0, 1), make([]int, 0, 1), make([]int, 0, 2)
	for rank := 14; rank >= 2; rank-- {
		switch count[rank] {
		case 4:
			four = append(four, rank)
		case 3:
			trips = append(trips, rank)
		case 2:
			pairs = append(pairs, rank)
		}
	}

	if len(four) == 1 {
		kicker := rankExcludingFromCount(count, four[0])
		return makeHandValue(FourOfAKind, four[0], kicker), nil
	}
	if len(trips) == 1 && len(pairs) == 1 {
		return makeHandValue(FullHouse, trips[0], pairs[0]), nil
	}
	if flush {
		down := descendingPresentRanks(presence)
		return makeHandValue(Flush, down[0], down[1], down[2], down[3], down[4]), nil
	}
	if straight {
		return makeHandValue(Straight, straightHigh), nil
	}
	if len(trips) == 1 {
		kickerRanks := excludingPresentRanksDesc(presence, trips[0])
		return makeHandValue(ThreeOfAKind, trips[0], kickerRanks[0], kickerRanks[1]), nil
	}
	if len(pairs) == 2 {
		kicker := rankExcludingFromCount(count, pairs[0], pairs[1])
		return makeHandValue(TwoPair, pairs[0], pairs[1], kicker), nil
	}
	if len(pairs) == 1 {
		kickerRanks := excludingPresentRanksDesc(presence, pairs[0])
		return makeHandValue(OnePair, pairs[0], kickerRanks[0], kickerRanks[1], kickerRanks[2]), nil
	}

	down := descendingPresentRanks(presence)
	return makeHandValue(HighCard, down[0], down[1], down[2], down[3], down[4]), nil
}

func descendingPresentRanks(presence [15]bool) []int {
	result := make([]int, 0, 5)
	for rank := 14; rank >= 2; rank-- {
		if presence[rank] {
			result = append(result, rank)
		}
	}
	return result
}

func excludingPresentRanksDesc(presence [15]bool, excluded ...int) []int {
	ex := map[int]bool{}
	for _, rank := range excluded {
		ex[rank] = true
	}
	result := make([]int, 0, 3)
	for rank := 14; rank >= 2; rank-- {
		if presence[rank] && !ex[rank] {
			result = append(result, rank)
		}
	}
	return result
}

func rankExcludingFromCount(count [15]int, excluded ...int) int {
	ex := map[int]bool{}
	for _, rank := range excluded {
		ex[rank] = true
	}
	for rank := 14; rank >= 2; rank-- {
		if count[rank] > 0 && !ex[rank] {
			return rank
		}
	}
	return 0
}
