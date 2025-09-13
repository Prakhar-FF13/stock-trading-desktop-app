package main

import (
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// related to window
var winWidth int32
var winHeight int32
var winMargin int32 = 50

// related to candle stick chart being drawn
var candlesMinLow float64
var candlesMaxHigh float64

// ohlc data (mock or from somewhere)
type OHLC struct {
	Open, High, Low, Close float64
	Timestamp              time.Time
}

// CandleData represents the position and dimensions of a candle stick for rendering
// For each OHLC data this is created.
type CandleData struct {
	X      int32
	Y      int32
	Height int32
	Width  int32
	Color  rl.Color
}

var mockData []OHLC

func init() {
	mockData = []OHLC{
		{Open: 100, High: 110, Low: 90, Close: 105, Timestamp: time.Now().Add(-4 * time.Hour)},
		{Open: 105, High: 115, Low: 95, Close: 100, Timestamp: time.Now().Add(-3 * time.Hour)},
		{Open: 100, High: 120, Low: 80, Close: 110, Timestamp: time.Now().Add(-2 * time.Hour)},
		{Open: 110, High: 130, Low: 100, Close: 120, Timestamp: time.Now().Add(-1 * time.Hour)},
	}
}

func GetMinimumAndMaximumInOHLC(ohlcs []OHLC) (minLow, maxHigh float64) {
	if len(ohlcs) == 0 {
		return 0, 0
	}
	minLow = ohlcs[0].Low
	maxHigh = ohlcs[0].High

	for _, ohlc := range ohlcs {
		if ohlc.Low < minLow {
			minLow = ohlc.Low
		}
		if ohlc.High > maxHigh {
			maxHigh = ohlc.High
		}
	}
	return minLow, maxHigh
}

// MapRange maps a value from one range [srcMin, srcMax] to another [dstMin, dstMax].
// If invert is true, the result is flipped within the destination range.
func MapRange(value, srcMin, srcMax, dstMin, dstMax float64, invert bool) float64 {
	if srcMax == srcMin {
		// avoid division by zero: map everything to middle of destination range
		return (dstMin + dstMax) / 2.0
	}

	// Normalize to 0..1
	t := (value - srcMin) / (srcMax - srcMin)

	if invert {
		t = 1.0 - t
	}

	// Scale to destination range
	return dstMin + t*(dstMax-dstMin)
}

func ConvertOHLCToWindowCoordinates(ohlc OHLC, minLow, maxHigh float64) (int32, int32, int32, int32) {
	candleLow := int32(MapRange(
		ohlc.Low,
		minLow,
		maxHigh, // source range
		0,
		float64(winHeight-2*winMargin), // destination range
		false,                          // invert so high prices are drawn near top
	))
	candleOpen := int32(MapRange(
		ohlc.Open,
		minLow,
		maxHigh, // source range
		0,
		float64(winHeight-2*winMargin), // destination range
		false,                          // invert so high prices are drawn near top
	))
	candleHigh := int32(MapRange(
		ohlc.High,
		minLow,
		maxHigh, // source range
		0,
		float64(winHeight-2*winMargin), // destination range
		false,                          // invert so high prices are drawn near top
	))
	candleClose := int32(MapRange(
		ohlc.Close,
		minLow,
		maxHigh, // source range
		0,
		float64(winHeight-2*winMargin), // destination range
		false,                          // invert so high prices are drawn near top
	))

	return candleLow, candleOpen, candleHigh, candleClose
}

// converts the ohlc open prices into positions for rendering
func TransformDataIntoPositions(ohlcs []OHLC) []CandleData {
	numCandles := int32(len(ohlcs))

	candlesMinLow, candlesMaxHigh = GetMinimumAndMaximumInOHLC(ohlcs)

	distanceBetweenCandles := int32(10)
	chartWidth := winWidth - int32(2*winMargin)
	widthOfEachCandle := (chartWidth - int32((numCandles-1)*distanceBetweenCandles)) / int32(numCandles)

	positions := make([]CandleData, len(ohlcs))
	for i, ohlc := range ohlcs {
		candleLow, _, candleHigh, _ := ConvertOHLCToWindowCoordinates(ohlc, candlesMinLow, candlesMaxHigh)

		positions[i] = CandleData{
			X:      (int32(i) * (widthOfEachCandle + distanceBetweenCandles)) + winMargin,
			Y:      candleLow + winMargin,
			Height: candleHigh - candleLow,
			Width:  widthOfEachCandle,
			Color:  rl.Green,
		}
		if ohlc.Close < ohlc.Open {
			positions[i].Color = rl.Red
		}
	}
	return positions
}

func DrawCandleSticks(ohlcs []OHLC) {
	numCandles := int32(len(ohlcs))
	if numCandles == 0 {
		return
	}

	candleSticks := TransformDataIntoPositions(ohlcs)
	for _, candle := range candleSticks {
		rl.DrawRectangle(candle.X, candle.Y, candle.Width, candle.Height, candle.Color)
	}
}

func main() {
	winWidth = 800
	winHeight = 600

	rl.InitWindow(winWidth, winHeight, "Trading Chart")
	defer rl.CloseWindow()

	for !rl.WindowShouldClose() {
		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)
		DrawCandleSticks(mockData)
		rl.EndDrawing()
	}
}
