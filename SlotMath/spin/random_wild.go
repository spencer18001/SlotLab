package spin

import (
	"fmt"
	"math"
	"math/rand"
)

type RandomWildSetting struct {
	Symbol       string
	CountWeights []int // 索引是 Wild 數量，值是權重
}

type randomWildFeature struct {
	symbol       string
	countWeights []int
	totalWeight  int
}

func newRandomWild(setting *RandomWildSetting, wilds map[string]bool, maxPositions int) (*randomWildFeature, error) {
	if setting == nil {
		return nil, nil
	}
	if !wilds[setting.Symbol] {
		return nil, fmt.Errorf("RandomWild Symbol %q is not configured in WildSymbols", setting.Symbol)
	}

	feature := &randomWildFeature{symbol: setting.Symbol, countWeights: setting.CountWeights}
	for count, weight := range setting.CountWeights {
		if weight < 0 || weight > math.MaxInt-feature.totalWeight {
			return nil, fmt.Errorf("invalid RandomWild weight %d for count %d", weight, count)
		}
		if weight > 0 && count > maxPositions {
			return nil, fmt.Errorf("RandomWild count %d exceeds board positions %d", count, maxPositions)
		}
		feature.totalWeight += weight
	}
	if feature.totalWeight == 0 {
		return nil, fmt.Errorf("RandomWild requires a positive total weight")
	}
	return feature, nil
}

func (f *randomWildFeature) apply(rng *rand.Rand, board Board) []Position {
	count := weightedIndex(rng, f.totalWeight, func(index int) int {
		return f.countWeights[index]
	}, len(f.countWeights))
	if count == 0 {
		return nil
	}

	var positions []Position
	for reelIndex, reel := range board {
		for rowIndex := range reel {
			positions = append(positions, Position{Reel: reelIndex, Row: rowIndex})
		}
	}
	rng.Shuffle(len(positions), func(i, j int) {
		positions[i], positions[j] = positions[j], positions[i]
	})
	positions = positions[:count]
	for _, position := range positions {
		board[position.Reel][position.Row] = f.symbol
	}
	return positions
}
