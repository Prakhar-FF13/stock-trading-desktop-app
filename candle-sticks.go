package main

import (
	"math"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// related to candle stick chart overall. This is for all OHLC data
// not just currently on screen
var ohlcMinLow float64
var ohlcMaxHigh float64

// current visible candle sticks on screen
var minVisibleTimestamp time.Time
var maxVisibleTimestamp time.Time

// CandleData represents the position and dimensions of a candle stick for rendering
// For each OHLC data this is created.
type CandleData struct {
	X      int32
	Y      int32
	Height int32
	Width  int32
	Color  rl.Color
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

func ConvertOHLCToWindowCoordinates(ohlc OHLC, minLow, maxHigh float64) (int32, int32, int32, int32) {
	candleLow := int32(MapRange(
		ohlc.Low,
		minLow,
		maxHigh, // source range
		0,
		float64(winHeight-2*winMargin), // destination range
		true,                           // invert so high prices are drawn near top (y axis is top - down for this library)
	))
	candleOpen := int32(MapRange(
		ohlc.Open,
		minLow,
		maxHigh, // source range
		0,
		float64(winHeight-2*winMargin), // destination range
		true,                           // invert so high prices are drawn near top
	))
	candleHigh := int32(MapRange(
		ohlc.High,
		minLow,
		maxHigh, // source range
		0,
		float64(winHeight-2*winMargin), // destination range
		true,                           // invert so high prices are drawn near top
	))
	candleClose := int32(MapRange(
		ohlc.Close,
		minLow,
		maxHigh, // source range
		0,
		float64(winHeight-2*winMargin), // destination range
		true,                           // invert so high prices are drawn near top
	))

	return candleLow, candleOpen, candleHigh, candleClose
}

// converts the ohlc open prices into positions for rendering
func TransformDataIntoPositions(ohlcs []OHLC) []CandleData {
	numCandles := int32(len(ohlcs))

	ohlcMinLow, ohlcMaxHigh = GetMinimumAndMaximumInOHLC(ohlcs)

	distanceBetweenCandles := int32(10)
	chartWidth := winWidth - int32(2*winMargin)

	widthOfEachCandle := max(5, (chartWidth-int32((numCandles-1)*distanceBetweenCandles))/int32(numCandles))

	visibleCount := chartWidth / (widthOfEachCandle + distanceBetweenCandles)

	if len(ohlcs) > int(visibleCount) {
		// if more candles than can be shown, show only the last ones that fit
		ohlcs = ohlcs[len(ohlcs)-int(visibleCount):]
		numCandles = int32(len(ohlcs))
		widthOfEachCandle = max(1, (chartWidth-int32((numCandles-1)*distanceBetweenCandles))/int32(numCandles))
	}

	minVisibleTimestamp = ohlcs[max(0, len(ohlcs)-int(visibleCount))].Timestamp
	maxVisibleTimestamp = ohlcs[len(ohlcs)-1].Timestamp

	positions := make([]CandleData, len(ohlcs))
	for i, ohlc := range ohlcs {
		candleLow, _, candleHigh, _ := ConvertOHLCToWindowCoordinates(ohlc, ohlcMinLow, ohlcMaxHigh)
		yTop := math.Min(float64(candleLow), float64(candleHigh)) + float64(winMargin)
		height := math.Abs(float64(candleHigh) - float64(candleLow))

		positions[i] = CandleData{
			X:      (int32(i) * (widthOfEachCandle + distanceBetweenCandles)) + winMargin,
			Y:      int32(yTop),
			Height: int32(height),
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
