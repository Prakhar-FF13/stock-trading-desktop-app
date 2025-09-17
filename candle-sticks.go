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
var chartScrollOffset float32
var targetScrollOffset float32
var followNewCandles bool = true

// constants related to candles
var distanceBetweenCandles = int32(10)
var widthOfEachCandle = int32(30)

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
	ohlcMinLow, ohlcMaxHigh = GetMinimumAndMaximumInOHLC(ohlcs)

	positions := make([]CandleData, len(ohlcs))
	for i, ohlc := range ohlcs {
		candleLow, _, candleHigh, _ := ConvertOHLCToWindowCoordinates(ohlc, ohlcMinLow, ohlcMaxHigh)
		yTop := math.Min(float64(candleLow), float64(candleHigh)) + float64(winMargin)
		height := math.Abs(float64(candleHigh) - float64(candleLow))

		positions[i] = CandleData{
			X:      int32(i),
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

	step := float32(distanceBetweenCandles + widthOfEachCandle)
	firstVisibleCandle := int32(chartScrollOffset / step)
	lastVisibleCandle := int32(math.Min(
		float64(numCandles-1),
		float64((chartScrollOffset+float32(winWidth-2*winMargin))/step),
	))

	minVisibleTimestamp = ohlcs[firstVisibleCandle].Timestamp
	maxVisibleTimestamp = ohlcs[lastVisibleCandle].Timestamp

	for i := firstVisibleCandle; i <= lastVisibleCandle; i++ {
		candle := candleSticks[i]
		candleXPos := int32(float32(i)*step - chartScrollOffset + float32(winMargin))
		candle.X = candleXPos
		rl.DrawRectangle(candle.X, candle.Y, candle.Width, candle.Height, candle.Color)
	}
}

// move chartScrollOffset towards targetScrollOffset on each frame
func UpdateScroll(dt float32) {
	speed := float32(12)                           // higher = faster catch-up
	t := 1 - float32(math.Exp(float64(-speed*dt))) // frame-rate independent smoothing
	chartScrollOffset += (targetScrollOffset - chartScrollOffset) * t
}

func UpdateTargetScroll(relativeMovement float32, numCandles int32) {
	step := float32(distanceBetweenCandles + widthOfEachCandle)
	maxScroll := float32(numCandles)*step - float32(winWidth-2*winMargin)
	if maxScroll < 0 {
		maxScroll = 0 // no scrolling needed if all candles fit
	}

	targetScrollOffset += relativeMovement
	if targetScrollOffset < 0 {
		targetScrollOffset = 0
	}
	if targetScrollOffset > maxScroll {
		targetScrollOffset = maxScroll
	}
}

func AtEndOfChart(totalCandles int, step float32, chartWidth int32) bool {
	// Total chart width in pixels
	totalWidth := float32(totalCandles) * step

	// How far we can scroll before hitting the right edge
	maxScroll := totalWidth - float32(chartWidth-2*winMargin)
	if maxScroll < 0 {
		maxScroll = 0
	}

	// Consider "at end" if we are within a small epsilon (5px)
	return chartScrollOffset >= maxScroll-5
}
