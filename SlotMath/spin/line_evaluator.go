package spin

import "fmt"

type LineEvaluator struct {
	paylines       [][]int
	pays           []PaytableEntry
	wilds          map[string]bool
	wildPaySymbol  string
	wildMultiplier int64
}

type LineResult struct {
	wins []LineWin
}

type LineMatch struct {
	baseSymbol            string
	matchCount            int // leadingWildMatchCount + baseMatchCount
	leadingWildMatchCount int
}

func newLineEvaluator(paylines [][]int, paytable Paytable, wildSymbols []string, wildMultiplier int64) *LineEvaluator {
	wilds := make(map[string]bool)
	for _, symbol := range wildSymbols {
		wilds[symbol] = true
	}
	wildPaySymbol := ""
	if len(wildSymbols) > 0 {
		wildPaySymbol = wildSymbols[0]
	}
	return &LineEvaluator{
		paylines: paylines, pays: paytable.Line, wilds: wilds,
		wildPaySymbol: wildPaySymbol, wildMultiplier: max(1, wildMultiplier),
	}
}

func (e *LineEvaluator) evaluate(b Board, activeLines int, betPerLine int64) (LineResult, error) {
	if activeLines <= 0 || activeLines > len(e.paylines) {
		return LineResult{}, fmt.Errorf("active lines %d is outside 1..%d", activeLines, len(e.paylines))
	}

	var result LineResult
	for lineIndex := 0; lineIndex < activeLines; lineIndex++ {
		win, ok := e.evaluateLine(lineIndex, e.paylines[lineIndex], b, betPerLine)
		if !ok {
			continue
		}

		result.wins = append(result.wins, win)
	}
	return result, nil
}

// 計算線獎
func (e *LineEvaluator) evaluateLine(lineIndex int, payline []int, b Board, betPerLine int64) (LineWin, bool) {
	symbols := symbolsForPayline(b, payline)
	match := analyzeLine(symbols, e.wilds)
	pay, multiplier, ok := e.bestPay(match, symbols)
	if !ok {
		return LineWin{}, false
	}
	return LineWin{
		LineIndex:          lineIndex,
		PaytableEntryIndex: pay.Index,
		Payout:             pay.Odds * betPerLine * multiplier,
		Multiplier:         multiplier,
		Positions:          linePositions(payline, pay.Count),
	}, true
}

func symbolsForPayline(b Board, payline []int) []string {
	symbols := make([]string, len(payline))
	for reel, row := range payline {
		symbols[reel] = b[reel][row]
	}
	return symbols
}

func analyzeLine(symbols []string, wilds map[string]bool) LineMatch {
	baseSymbol := ""
	baseMatchCount := 0
	leadingWildMatchCount := 0
	for _, symbol := range symbols {
		if baseSymbol == "" {
			if wilds[symbol] {
				leadingWildMatchCount++
				continue
			}

			baseSymbol = symbol
			baseMatchCount++
			continue
		}

		if symbol != baseSymbol && !wilds[symbol] {
			break
		}

		baseMatchCount++
	}

	return LineMatch{
		baseSymbol:            baseSymbol,
		matchCount:            leadingWildMatchCount + baseMatchCount,
		leadingWildMatchCount: leadingWildMatchCount,
	}
}

func (e *LineEvaluator) bestPay(match LineMatch, symbols []string) (PaytableEntry, int64, bool) {
	var multipliers []int64 // 依賠付長度記錄累積倍率
	if e.wildMultiplier > 1 {
		multipliers = make([]int64, match.matchCount+1)
		multipliers[0] = 1
		for reel, symbol := range symbols[:match.matchCount] {
			multipliers[reel+1] = multipliers[reel]
			if e.wilds[symbol] {
				multipliers[reel+1] *= e.wildMultiplier
			}
		}
	}
	var best PaytableEntry
	var bestMultiplier, bestPayout int64
	bestIsBase := false
	found := false
	for _, pay := range e.pays {
		isBase := match.baseSymbol == "" || pay.Symbol == match.baseSymbol

		var maxCount int
		switch {
		case isBase:
			maxCount = match.matchCount
		case pay.Symbol == e.wildPaySymbol:
			maxCount = match.leadingWildMatchCount
		default:
			continue
		}

		if pay.Count > maxCount {
			continue
		}
		multiplier := int64(1)
		if multipliers != nil {
			multiplier = multipliers[pay.Count]
		}
		payout := pay.Odds * multiplier
		if !found || payout > bestPayout || (payout == bestPayout && isBase && !bestIsBase) {
			best = pay
			bestMultiplier = multiplier
			bestPayout = payout
			bestIsBase = isBase
			found = true
		}
	}
	return best, bestMultiplier, found
}

func linePositions(payline []int, count int) []Position {
	if count > len(payline) {
		count = len(payline)
	}
	positions := make([]Position, 0, count)
	for reel := 0; reel < count; reel++ {
		positions = append(positions, Position{Reel: reel, Row: payline[reel]})
	}
	return positions
}
