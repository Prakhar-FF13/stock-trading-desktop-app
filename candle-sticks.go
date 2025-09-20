package main

import (
	"fmt"
	"math"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// chart state
var ohlcMinLow float64
var ohlcMaxHigh float64
var minVisibleTimestamp time.Time
var maxVisibleTimestamp time.Time
var chartScrollOffset float32
var targetScrollOffset float32
var zoomLevel float32 = 1.0 // 1.0 = 100%

// candle constants
var distanceBetweenCandles = float32(10)
var widthOfEachCandle = float32(30)

type CandleData struct {
	X, Y   int32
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
	candleLow := int32(MapRange(ohlc.Low, minLow, maxHigh, 0, float64(winHeight-2*winMargin), true))
	candleOpen := int32(MapRange(ohlc.Open, minLow, maxHigh, 0, float64(winHeight-2*winMargin), true))
	candleHigh := int32(MapRange(ohlc.High, minLow, maxHigh, 0, float64(winHeight-2*winMargin), true))
	candleClose := int32(MapRange(ohlc.Close, minLow, maxHigh, 0, float64(winHeight-2*winMargin), true))
	return candleLow, candleOpen, candleHigh, candleClose
}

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
			Width:  GetCandleWidth(),
			Color:  rl.Fade(rl.Green, 0.6),
		}
		if ohlc.Close < ohlc.Open {
			positions[i].Color = rl.Fade(rl.Red, 0.6)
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
	candleWidth := GetCandleWidth()
	step := GetStep()

	firstVisibleCandle := int32(chartScrollOffset / step)
	lastVisibleCandle := int32(math.Min(
		float64(numCandles-1),
		float64((chartScrollOffset+float32(winWidth-2*winMargin))/step),
	))

	minVisibleTimestamp = ohlcs[firstVisibleCandle].Timestamp
	maxVisibleTimestamp = ohlcs[lastVisibleCandle].Timestamp

	mx := rl.GetMouseX()
	my := rl.GetMouseY()

	var hoveredIndex int32 = -1

	rl.BeginScissorMode(winMargin, winMargin, winWidth-2*winMargin, winHeight-2*winMargin)

	for i := firstVisibleCandle; i <= lastVisibleCandle; i++ {
		candle := &candleSticks[i] // use pointer to modify original
		candleXPos := int32(float32(i)*step - chartScrollOffset + float32(winMargin))
		candle.X = candleXPos

		if candleXPos+candleWidth < winMargin || candleXPos > winWidth-winMargin {
			continue
		}

		// Draw candle
		rl.DrawRectangle(candle.X, candle.Y, candleWidth, candle.Height, candle.Color)

		// Hover detection
		if mx >= candle.X && mx <= candle.X+candleWidth &&
			my >= candle.Y && my <= candle.Y+candle.Height {
			hoveredIndex = i
		}
	}

	DrawSMA(smaValues, firstVisibleCandle, lastVisibleCandle)
	DrawEMA(emaValues, firstVisibleCandle, lastVisibleCandle)
	DrawBB(firstVisibleCandle, lastVisibleCandle)

	rl.EndScissorMode()

	DrawIndicatorsLegend()

	if hoveredIndex != -1 {
		DrawToolTipAndCrossHair(
			ohlcs[hoveredIndex],
			candleWidth,
			candleSticks[hoveredIndex],
			mx,
			my,
			maxVisibleTimestamp.Sub(minVisibleTimestamp),
		)
	}
}

func DrawToolTipAndCrossHair(
	ohlc OHLC,
	candleWidth int32,
	candleStick CandleData,
	mx int32,
	my int32,
	totalVisibleTimestamp time.Duration,
) {
	candle := candleStick
	labelWidth := int32(100)
	labelHeight := int32(70)
	labelXPos := candle.X + candleWidth + 5
	labelYPos := candle.Y - labelHeight/2
	if labelYPos < 0 {
		labelYPos = 0
	} else if labelYPos+labelHeight > winHeight {
		labelYPos = winHeight - labelHeight
	}

	rl.DrawRectangle(labelXPos, labelYPos, labelWidth, labelHeight, rl.Black)
	rl.DrawText(fmt.Sprintf("Open: %.2f", ohlc.Open), labelXPos+2, labelYPos+2, 10, rl.White)
	rl.DrawText(fmt.Sprintf("High: %.2f", ohlc.High), labelXPos+2, labelYPos+12, 10, rl.White)
	rl.DrawText(fmt.Sprintf("Low: %.2f", ohlc.Low), labelXPos+2, labelYPos+22, 10, rl.White)
	rl.DrawText(fmt.Sprintf("Close: %.2f", ohlc.Close), labelXPos+2, labelYPos+32, 10, rl.White)
	rl.DrawText(fmt.Sprintf("Time: %s", formatTimeForXAxis(ohlc.Timestamp, totalVisibleTimestamp)),
		labelXPos+2, labelYPos+52, 10, rl.White)

	if mx < winMargin {
		mx = winMargin
	}
	if mx > winWidth-winMargin {
		mx = winWidth - winMargin
	}
	if my < winMargin {
		my = winMargin
	}
	if my > winHeight-winMargin {
		my = winHeight - winMargin
	}

	darkGray := rl.NewColor(64, 64, 64, 255)                        // RGB(64,64,64), fully opaque
	rl.DrawLine(mx, winMargin, mx, winHeight-winMargin/2, darkGray) // vertical
	rl.DrawLine(winMargin/2, my, winWidth-winMargin, my, darkGray)  // horizontal
}

func UpdateScroll(dt float32) {
	speed := float32(12)
	t := 1 - float32(math.Exp(float64(-speed*dt)))
	chartScrollOffset += (targetScrollOffset - chartScrollOffset) * t
}

func UpdateTargetScroll(relativeMovement float32, numCandles int32) {
	step := GetStep()
	maxScroll := float32(numCandles)*step - float32(winWidth-2*winMargin)
	if maxScroll < 0 {
		maxScroll = 0
	}
	targetScrollOffset += relativeMovement
	if targetScrollOffset < 0 {
		targetScrollOffset = 0
	}
	if targetScrollOffset > maxScroll {
		targetScrollOffset = maxScroll
	}
}

func AtEndOfChart(totalCandles int, chartWidth int32) bool {
	step := GetStep()
	totalWidth := float32(totalCandles) * step
	maxScroll := totalWidth - float32(chartWidth-2*winMargin)
	if maxScroll < 0 {
		maxScroll = 0
	}
	return chartScrollOffset >= maxScroll-5
}

// step changes based on zoom level
func GetStep() float32 {
	return (distanceBetweenCandles + widthOfEachCandle) * zoomLevel
}

// changes candle width based on zoom level.
func GetCandleWidth() int32 {
	return int32(widthOfEachCandle * zoomLevel)
}

/*
*
ZoomAt updates the step i.e width of candles

@param - mouseX - tells the mouse position in cursor
@param - wheel - tells how much have we scrolled via mouse
@param - numCandles - total candles
*/
func ZoomAt(mouseX int32, wheel float32, numCandles int32) {
	oldStep := GetStep() // current candle width + spacing between each candle

	// convert screen mouse position to chart position
	// chart position we ignore the margins
	mouseChartX := float32(mouseX - winMargin)
	// if mouse position outside of chart drawing area
	if mouseChartX < 0 {
		mouseChartX = 0
	}

	// gives the current handle we are hovering on.
	// chartScrollOffset tells the starting of drawing candles
	// mouseChartX tells in the drawn chart where is the mouse
	// dividing by step tells the candle index.
	candleIndex := (chartScrollOffset + mouseChartX) / oldStep

	// controls how faster to zoom in and out.
	zoomFactor := float32(1.0 + wheel*0.1)
	zoomLevel *= zoomFactor

	// clamp the zoom level to make sure candles do not get too small or large.
	if zoomLevel < 0.2 {
		zoomLevel = 0.2
	}
	if zoomLevel > 5.0 {
		zoomLevel = 5.0
	}

	// update the new step
	newStep := GetStep()

	// since the sizing and spacing changed, to draw chartScrollOffset has to now be updated.
	// candleIndex*newStep gives the index
	// we subtract mouseChartX to make sure the candle under the mouse stays at the same position.
	chartScrollOffset = candleIndex*newStep - mouseChartX

	// make sure when we scroll we always have some candles in the visible area
	// prevents index out of bounds issue
	// numCandles*newStep is the total horizontal size of all candles in pixels
	// subtracting the chartArea i.e window width and 2*margin tells how much
	// can the candles be scrolled.
	maxScroll := float32(numCandles)*newStep - float32(winWidth-2*winMargin)

	// all candles can be fit inside the chart area.
	if maxScroll < 0 {
		maxScroll = 0
	}

	// clamp the chart scoll offset area.
	if chartScrollOffset < 0 {
		chartScrollOffset = 0
	}
	if chartScrollOffset > maxScroll {
		chartScrollOffset = maxScroll
	}

	targetScrollOffset = chartScrollOffset
}
