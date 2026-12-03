package spin

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
)

const superStackMarker = "SS"

type SuperStackSetting struct {
	Weights map[string][]int // [symbol][reel] -> weight
}

type superStackReel struct {
	symbols     []string
	weights     []int
	totalWeight int
}

type SuperStackResult struct {
	Reel      int        // 轉換的軸索引，從 0 開始
	Symbol    string     // 此軸抽中的符號
	Positions []Position // 原本是 SS 的位置
}

func newSuperStack(setting *SuperStackSetting, numReels int, cascading bool) ([]superStackReel, error) {
	if setting == nil {
		return nil, nil
	}
	if cascading {
		return nil, fmt.Errorf("SuperStack does not support Cascading")
	}

	symbols := make([]string, 0, len(setting.Weights))
	for symbol := range setting.Weights {
		symbols = append(symbols, symbol)
	}
	sort.Strings(symbols) // 固定權重表順序，讓相同 seed 可重現結果

	reels := make([]superStackReel, numReels)
	for _, symbol := range symbols {
		if symbol == "" || symbol == superStackMarker {
			return nil, fmt.Errorf("invalid SuperStack replacement symbol %q", symbol)
		}
		weights := setting.Weights[symbol]
		if len(weights) != numReels {
			return nil, fmt.Errorf("SuperStack symbol %q has %d weights, expected %d", symbol, len(weights), numReels)
		}
		for index, weight := range weights {
			reel := &reels[index]
			if weight < 0 || weight > math.MaxInt-reel.totalWeight {
				return nil, fmt.Errorf("invalid SuperStack weight %d for symbol %q on reel %d", weight, symbol, index+1)
			}
			if weight > 0 {
				reel.symbols = append(reel.symbols, symbol)
				reel.weights = append(reel.weights, weight)
				reel.totalWeight += weight
			}
		}
	}
	for index, reel := range reels {
		if reel.totalWeight == 0 {
			return nil, fmt.Errorf("SuperStack reel %d requires a positive total weight", index+1)
		}
	}
	return reels, nil
}

func applySuperStack(rng *rand.Rand, board Board, reels []superStackReel) []SuperStackResult {
	var results []SuperStackResult
	for reelIndex, reel := range board {
		result := SuperStackResult{Reel: reelIndex}
		for row, symbol := range reel {
			if symbol != superStackMarker {
				continue
			}
			if result.Symbol == "" {
				weights := reels[reelIndex]
				index := weightedIndex(rng, weights.totalWeight, func(index int) int {
					return weights.weights[index]
				}, len(weights.weights))
				result.Symbol = weights.symbols[index]
			}
			reel[row] = result.Symbol
			result.Positions = append(result.Positions, Position{Reel: reelIndex, Row: row})
		}
		if result.Symbol != "" {
			results = append(results, result)
		}
	}
	return results
}
