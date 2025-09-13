package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var numPointsOnYAxis float64 = 3.0

func GenerateYAxisPoints() []float64 {
	var points []float64
	if ohlcMinLow == ohlcMaxHigh {
		// If all OHLC values are the same, just return that single value
		points = append(points, ohlcMinLow)
		return points
	}

	rangeSpan := ohlcMaxHigh - ohlcMinLow
	step := rangeSpan / numPointsOnYAxis

	for i := 0; i <= int(numPointsOnYAxis); i++ {
		point := ohlcMinLow + step*float64(i)
		points = append(points, point)
	}

	points = append(points, ohlcMaxHigh) // Ensure max value is included
	return points
}

func DrawYAxis() {
	yAxisPoints := GenerateYAxisPoints()
	rl.DrawLine(winMargin, winMargin, winMargin, winHeight-winMargin, rl.White)

	for _, point := range yAxisPoints {
		y := int32(MapRange(
			point,
			ohlcMinLow,
			ohlcMaxHigh, // source range
			0,
			float64(winHeight-2*winMargin), // destination range
			true,                           // invert so high prices are drawn near top
		))
		y += winMargin // offset by margin

		rl.DrawLine(winMargin-5, y, winMargin+5, y, rl.White)
		label := fmt.Sprintf("%.2f", point)
		rl.DrawText(label, winMargin-10-int32(len(label)*7), y-7, 10, rl.White)
	}
}
