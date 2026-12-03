package spin

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// 遊戲模式
type Mode string

const (
	ModeBase Mode = "base"
	ModeFree Mode = "free"
)

type GameSetting struct {
	path        string
	baseSetting GameBaseSetting
	paylines    [][]int // [line][reel] -> rowIndex
	paytable    Paytable
	reels       map[Mode][][]string // [mode][reel][stop] -> symbol
	reelHeights *reelHeightTable
}

type GameBaseSetting struct {
	GameID                 string
	Description            string
	BetPerLine             int64 // 押一條線要幾分 (可以由當次總押注算出押幾條線)
	WayPayBet              int64
	NumRows                int         // 盤面每軸有幾列
	ReelHeightWeights      map[int]int // 各軸共用的可見高度權重
	DrawMode               string
	Cascading              bool
	WildSymbols            []string
	WildMultiplier         int64 // 線獎中每個 Wild 的倍率，0 表示未設定
	StickyWild             bool  // Free Game 中出現的 Wild 固定於原位置
	ExpandingWild          bool  // 盤面出現 Wild 時展開整軸
	MiddleRowExpandingWild bool  // 中列出現 Wild 時展開整軸
	RandomWild             *RandomWildSetting
	MegaSymbol             *MegaSymbolSetting
	SuperStack             *SuperStackSetting
}

type MegaSymbolSetting struct {
	Mode    Mode
	Cases   []MegaSymbolCase
	Symbols []MegaSymbolWeight
}

type MegaSymbolCase struct {
	Weight int
	Rows   []int
}

type MegaSymbolWeight struct {
	Symbol string
	Weight int
}

type Paytable struct {
	Line    []PaytableEntry
	Way     []PaytableEntry
	Scatter []PaytableEntry
}

type PaytableEntry struct {
	Index     int `json:"-"`
	Symbol    string
	Count     int
	Odds      int64
	FreeSpins int
}

func Load(gamePath string, seed int64) (*Engine, error) {
	gameSetting, err := loadGameSetting(gamePath)
	if err != nil {
		return nil, err
	}
	return newEngine(gameSetting, seed)
}

func loadGameSetting(gamePath string) (GameSetting, error) {
	if gamePath == "" {
		return GameSetting{}, fmt.Errorf("game path is required")
	}

	var cfg GameBaseSetting
	if err := loadJSON(filepath.Join(gamePath, "config.json"), &cfg); err != nil {
		return GameSetting{}, err
	}
	reelHeights, err := newReelHeightTable(cfg.ReelHeightWeights)
	if err != nil {
		return GameSetting{}, err
	}
	var paylines [][]int
	if err := loadJSON(filepath.Join(gamePath, "paylines.json"), &paylines); err != nil {
		return GameSetting{}, err
	}
	var paytable Paytable
	if err := loadJSON(filepath.Join(gamePath, "paytable.json"), &paytable); err != nil {
		return GameSetting{}, err
	}
	setPaytableIndexes(&paytable)

	baseReels, err := loadReelsCSV(filepath.Join(gamePath, "reels.csv"))
	if err != nil {
		return GameSetting{}, fmt.Errorf("load base reels: %w", err)
	}
	reels := map[Mode][][]string{ModeBase: baseReels}

	freeReels, err := loadReelsCSV(filepath.Join(gamePath, "reels_free.csv"))
	if err == nil {
		reels[ModeFree] = freeReels
	} else if !errors.Is(err, os.ErrNotExist) {
		return GameSetting{}, fmt.Errorf("load free reels: %w", err)
	}

	gameSetting := GameSetting{path: gamePath, baseSetting: cfg, paylines: paylines, paytable: paytable, reels: reels, reelHeights: reelHeights}
	if err := validateGameSetting(gameSetting); err != nil {
		return GameSetting{}, err
	}
	return gameSetting, nil
}

func setPaytableIndexes(paytable *Paytable) {
	for index := range paytable.Line {
		paytable.Line[index].Index = index
	}
	for index := range paytable.Way {
		paytable.Way[index].Index = index
	}
	for index := range paytable.Scatter {
		paytable.Scatter[index].Index = index
	}
}

func loadJSON(path string, target any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return nil
}

func loadReelsCSV(path string) ([][]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open reels csv %s: %w", path, err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.TrimLeadingSpace = true
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read reels csv %s: %w", path, err)
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("reels csv %s is empty", path)
	}

	numReels := len(records[0])
	if numReels == 0 {
		return nil, fmt.Errorf("reels csv %s has no reels", path)
	}

	reels := make([][]string, numReels)
	for rowIndex, record := range records {
		if len(record) != numReels {
			return nil, fmt.Errorf("reels csv %s row %d has %d columns, expected %d", path, rowIndex+1, len(record), numReels)
		}

		for reelIndex, value := range record {
			symbol := strings.TrimSpace(value)
			if symbol == "" {
				continue
			}

			reels[reelIndex] = append(reels[reelIndex], symbol)
		}
	}

	for reelIndex, reel := range reels {
		if len(reel) == 0 {
			return nil, fmt.Errorf("reels csv %s reel %d is empty", path, reelIndex)
		}
	}

	return reels, nil
}

func validateGameSetting(gameSetting GameSetting) error {
	baseSetting := gameSetting.baseSetting
	baseReels, ok := gameSetting.reels[ModeBase]
	if !ok || len(baseReels) == 0 {
		return fmt.Errorf("base reels are required")
	}
	reelCount := len(baseReels)

	if baseSetting.GameID == "" {
		return fmt.Errorf("config GameID is required")
	}
	if baseSetting.BetPerLine < 0 {
		return fmt.Errorf("BetPerLine cannot be negative")
	}
	if baseSetting.WildMultiplier < 0 {
		return fmt.Errorf("WildMultiplier cannot be negative")
	}
	if len(gameSetting.paytable.Line) > 0 && baseSetting.BetPerLine == 0 {
		return fmt.Errorf("BetPerLine must be greater than zero when line pays are configured")
	}
	drawMode, err := parseDrawMode(baseSetting.DrawMode)
	if err != nil {
		return err
	}
	if baseSetting.Cascading && drawMode != drawModeReelStrips {
		return fmt.Errorf("Cascading requires DrawMode %q", drawModeReelStrips)
	}
	minRows, maxRows := baseSetting.NumRows, baseSetting.NumRows
	if heights := gameSetting.reelHeights; heights != nil {
		minRows, maxRows = heights.values[0], heights.values[len(heights.values)-1]
		if drawMode != drawModeReelStrips {
			return fmt.Errorf("ReelHeightWeights requires DrawMode %q", drawModeReelStrips)
		}
		if baseSetting.Cascading || baseSetting.StickyWild {
			return fmt.Errorf("ReelHeightWeights cannot be combined with Cascading or StickyWild")
		}
	}
	if minRows <= 0 {
		return fmt.Errorf("NumRows must be greater than zero")
	}

	for lineIndex, line := range gameSetting.paylines {
		if len(line) != reelCount {
			return fmt.Errorf("payline %d has %d entries, expected %d", lineIndex, len(line), reelCount)
		}
		for reelIndex, row := range line {
			if row < 0 || row >= minRows {
				return fmt.Errorf("payline %d reel %d row %d is outside 0..%d", lineIndex, reelIndex, row, minRows-1)
			}
		}
	}

	if err := validatePaytableEntries("line", gameSetting.paytable.Line); err != nil {
		return err
	}
	for index, pay := range gameSetting.paytable.Line {
		if pay.FreeSpins != 0 {
			return fmt.Errorf("line pay %d cannot award FreeSpins", index)
		}
	}
	if err := validatePaytableEntries("way", gameSetting.paytable.Way); err != nil {
		return err
	}
	if len(gameSetting.paytable.Way) > 0 && baseSetting.WayPayBet <= 0 {
		return fmt.Errorf("WayPayBet must be greater than zero when way pays are configured")
	}
	for index, pay := range gameSetting.paytable.Way {
		if pay.FreeSpins != 0 {
			return fmt.Errorf("way pay %d cannot award FreeSpins", index)
		}
	}
	if err := validatePaytableEntries("scatter", gameSetting.paytable.Scatter); err != nil {
		return err
	}
	for _, pay := range gameSetting.paytable.Scatter {
		if pay.FreeSpins > 0 {
			if _, ok := gameSetting.reels[ModeFree]; !ok {
				return fmt.Errorf("free reels are required when scatter pays award FreeSpins")
			}
			break
		}
	}
	if baseSetting.StickyWild {
		if len(baseSetting.WildSymbols) == 0 {
			return fmt.Errorf("StickyWild requires WildSymbols")
		}
		if _, ok := gameSetting.reels[ModeFree]; !ok {
			return fmt.Errorf("StickyWild requires free reels")
		}
		if baseSetting.Cascading {
			return fmt.Errorf("StickyWild does not support Cascading")
		}
	}
	if baseSetting.ExpandingWild && len(baseSetting.WildSymbols) == 0 {
		return fmt.Errorf("ExpandingWild requires WildSymbols")
	}
	if baseSetting.MiddleRowExpandingWild && len(baseSetting.WildSymbols) == 0 {
		return fmt.Errorf("MiddleRowExpandingWild requires WildSymbols")
	}
	if baseSetting.MegaSymbol != nil {
		megaMode := baseSetting.MegaSymbol.Mode
		if megaMode == "" {
			megaMode = ModeBase
		}
		if megaMode != ModeBase && megaMode != ModeFree {
			return fmt.Errorf("MegaSymbol Mode %q is unsupported", megaMode)
		}
		if _, ok := gameSetting.reels[megaMode]; !ok {
			return fmt.Errorf("MegaSymbol requires %s reels", megaMode)
		}
		if len(baseSetting.MegaSymbol.Cases) == 0 {
			return fmt.Errorf("MegaSymbol Cases are required")
		}
		for caseIndex, megaCase := range baseSetting.MegaSymbol.Cases {
			if megaCase.Weight <= 0 {
				return fmt.Errorf("MegaSymbol case %d Weight must be greater than zero", caseIndex)
			}
			for _, row := range megaCase.Rows {
				if row < 0 || row >= minRows {
					return fmt.Errorf("MegaSymbol case %d row %d is outside 0..%d", caseIndex, row, minRows-1)
				}
			}
		}
		if len(baseSetting.MegaSymbol.Symbols) == 0 {
			return fmt.Errorf("MegaSymbol Symbols are required")
		}
		for symbolIndex, symbol := range baseSetting.MegaSymbol.Symbols {
			if symbol.Symbol == "" {
				return fmt.Errorf("MegaSymbol symbol %d Symbol is required", symbolIndex)
			}
			if symbol.Weight <= 0 {
				return fmt.Errorf("MegaSymbol symbol %d Weight must be greater than zero", symbolIndex)
			}
		}
	}

	for mode, reel := range gameSetting.reels {
		if mode != ModeBase && mode != ModeFree {
			return fmt.Errorf("unsupported reel mode %q", mode)
		}
		if len(reel) != reelCount {
			return fmt.Errorf("%s reels count %d does not match base reels count %d", mode, len(reel), reelCount)
		}
		for reelIndex, reel := range reel {
			if len(reel) < maxRows {
				return fmt.Errorf("%s reel %d has %d stops, needs at least %d for the configured height", mode, reelIndex, len(reel), maxRows)
			}
		}
	}
	return nil
}

func validatePaytableEntries(kind string, entries []PaytableEntry) error {
	for index, pay := range entries {
		if pay.Symbol == "" {
			return fmt.Errorf("%s pay %d symbol is required", kind, index)
		}
		if pay.Count <= 0 {
			return fmt.Errorf("%s pay %d count must be greater than zero", kind, index)
		}
		if pay.Odds < 0 {
			return fmt.Errorf("%s pay %d odds cannot be negative", kind, index)
		}
		if pay.FreeSpins < 0 {
			return fmt.Errorf("%s pay %d FreeSpins cannot be negative", kind, index)
		}
	}
	return nil
}
