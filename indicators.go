package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var (
	smaValues []float64
	emaValues []float64
	smaPeriod = 5
	emaPeriod = 5
	bbUpper   []float64
	bbLower   []float64
	bbPeriod  = 5   // number of candles
	bbK       = 2.0 // number of standard deviations
)

func updateSMA() {
	if len(mockData) < smaPeriod {
		return
	}
	// Rolling sum (efficient way)
	sum := 0.0
	for i := len(mockData) - smaPeriod; i < len(mockData); i++ {
		sum += mockData[i].Close
	}
	smaValues = append(smaValues, sum/float64(smaPeriod))
}

func updateEMA(c OHLC) {
	if len(mockData) < emaPeriod {
		return
	}
	k := 2.0 / float64(emaPeriod+1)
	if len(emaValues) == 0 {
		// Seed EMA with SMA of first emaPeriod closes
		sum := 0.0
		for i := len(mockData) - emaPeriod; i < len(mockData); i++ {
			sum += mockData[i].Close
		}
		emaValues = append(emaValues, sum/float64(emaPeriod))
	} else {
		prevEMA := emaValues[len(emaValues)-1]
		emaValues = append(emaValues, (c.Close-prevEMA)*k+prevEMA)
	}
}

func MapPriceToY(price float64) int32 {
	return int32(MapRange(
		price,
		ohlcMinLow,
		ohlcMaxHigh,
		float64(winMargin),
		float64(winHeight-winMargin),
		true, // invert for Y axis (higher price near top)
	))
}

func updateBB() {
	if len(mockData) < bbPeriod {
		return
	}

	sum := 0.0
	for i := len(mockData) - bbPeriod; i < len(mockData); i++ {
		sum += mockData[i].Close
	}
	sma := sum / float64(bbPeriod)

	// Calculate standard deviation
	variance := 0.0
	for i := len(mockData) - bbPeriod; i < len(mockData); i++ {
		diff := mockData[i].Close - sma
		variance += diff * diff
	}
	variance /= float64(bbPeriod)
	stddev := math.Sqrt(variance)

	bbUpper = append(bbUpper, sma+bbK*stddev)
	bbLower = append(bbLower, sma-bbK*stddev)
}

func DrawSMA(sma []float64, firstVisibleCandle, lastVisibleCandle int32) {
	if len(sma) == 0 || len(mockData) < smaPeriod {
		return
	}

	step := GetStep()

	// Calculate visible range in SMA array
	start := int32(0)
	if firstVisibleCandle > int32(smaPeriod-1) {
		start = firstVisibleCandle - int32(smaPeriod-1)
	}
	end := int32(len(sma) - 1)
	if lastVisibleCandle-int32(smaPeriod-1) < end {
		end = lastVisibleCandle - int32(smaPeriod-1)
	}

	// Start point
	prevX := float32(winMargin) + float32(start+int32(smaPeriod-1))*step - chartScrollOffset
	prevY := float32(MapPriceToY(sma[start]))

	for i := start + 1; i <= end; i++ {
		x := float32(winMargin) + float32(i+int32(smaPeriod-1))*step - chartScrollOffset
		y := float32(MapPriceToY(sma[i]))

		// Only draw visible segments
		if x >= float32(winMargin) && x <= float32(winWidth-winMargin) {
			rl.DrawLineEx(rl.Vector2{X: prevX, Y: prevY}, rl.Vector2{X: x, Y: y}, 2, rl.Gray)
		}

		prevX, prevY = x, y
	}
}

func DrawEMA(ema []float64, firstVisibleCandle, lastVisibleCandle int32) {
	if len(ema) == 0 || len(mockData) < emaPeriod {
		return
	}

	step := GetStep()

	// Calculate visible range in EMA array
	start := int32(0)
	if firstVisibleCandle > int32(emaPeriod-1) {
		start = firstVisibleCandle - int32(emaPeriod-1)
	}
	end := int32(len(ema) - 1)
	if lastVisibleCandle-int32(emaPeriod-1) < end {
		end = lastVisibleCandle - int32(emaPeriod-1)
	}

	// Start point
	prevX := float32(winMargin) + float32(start+int32(emaPeriod-1))*step - chartScrollOffset
	prevY := float32(MapPriceToY(ema[start]))

	for i := start + 1; i <= end; i++ {
		x := float32(winMargin) + float32(i+int32(emaPeriod-1))*step - chartScrollOffset
		y := float32(MapPriceToY(ema[i]))

		// Only draw visible segments
		if x >= float32(winMargin) && x <= float32(winWidth-winMargin) {
			rl.DrawLineEx(rl.Vector2{X: prevX, Y: prevY}, rl.Vector2{X: x, Y: y}, 2, rl.Purple)
		}

		prevX, prevY = x, y
	}
}

func DrawBB(firstVisibleCandle, lastVisibleCandle int32) {
	if len(bbUpper) == 0 || len(bbLower) == 0 || len(smaValues) == 0 {
		return
	}

	step := GetStep()

	// Determine starting index in BB arrays
	bbStartOffset := int32(len(mockData)) - int32(len(bbUpper))
	if bbStartOffset < 0 {
		bbStartOffset = 0
	}

	prevUpperX, prevUpperY := float32(0), float32(0)
	prevLowerX, prevLowerY := float32(0), float32(0)
	firstPointDrawn := false

	for i := firstVisibleCandle; i <= lastVisibleCandle; i++ {
		arrIdx := int(i - bbStartOffset)
		if arrIdx < 0 || arrIdx >= len(bbUpper) {
			continue
		}

		x := float32(winMargin) + float32(i)*step - chartScrollOffset
		upperY := float32(MapPriceToY(bbUpper[arrIdx]))
		lowerY := float32(MapPriceToY(bbLower[arrIdx]))

		if x < float32(winMargin) || x > float32(winWidth-winMargin) {
			continue
		}

		if firstPointDrawn {
			rl.DrawLineEx(rl.Vector2{X: prevUpperX, Y: prevUpperY}, rl.Vector2{X: x, Y: upperY}, 2, rl.Blue)
			rl.DrawLineEx(rl.Vector2{X: prevLowerX, Y: prevLowerY}, rl.Vector2{X: x, Y: lowerY}, 2, rl.Blue)
		} else {
			firstPointDrawn = true
		}

		prevUpperX, prevUpperY = x, upperY
		prevLowerX, prevLowerY = x, lowerY
	}
}

func DrawIndicatorsLegend() {
	legendX := winWidth - winMargin + 20 // outside main chart area
	legendY := winMargin

	rectSize := int32(10)
	spacing := int32(20)

	// SMA
	rl.DrawRectangle(legendX, legendY, rectSize, rectSize, rl.Gray)
	rl.DrawText("SMA", legendX+rectSize+5, legendY, 12, rl.Black)

	// EMA
	rl.DrawRectangle(legendX, legendY+spacing, rectSize, rectSize, rl.Purple)
	rl.DrawText("EMA", legendX+rectSize+5, legendY+spacing, 12, rl.Black)

	// Bollinger bands
	rl.DrawRectangle(legendX, legendY+2*spacing, rectSize, rectSize, rl.Blue)
	rl.DrawText("Bollinger Bands", legendX+rectSize+5, legendY+2*spacing, 12, rl.Black)
}
