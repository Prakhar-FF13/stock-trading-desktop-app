package main

import (
	"fmt"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var numPointsOnYAxis float64 = 3.0
var numPointsOnXAxis float64 = 3.0

func GenerateAxisPoints(low, high, numPoints float64) []float64 {
	var points []float64
	if low == high {
		// If all OHLC values are the same, just return that single value
		points = append(points, low)
		return points
	}

	rangeSpan := high - low
	step := rangeSpan / numPoints

	for i := 0; i <= int(numPoints); i++ {
		point := low + step*float64(i)
		points = append(points, point)
	}

	points = append(points, high) // Ensure max value is included
	return points
}

func DrawYAxis() {
	yAxisPoints := GenerateAxisPoints(ohlcMinLow, ohlcMaxHigh, numPointsOnYAxis)
	rl.DrawLine(winMargin/2, winMargin, winMargin/2, winHeight-winMargin, rl.White)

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

		rl.DrawLine(winMargin/2-5, y, winMargin/2+5, y, rl.White)
		label := fmt.Sprintf("%.2f", point)
		rl.DrawText(label, winMargin/2-10-int32(len(label)*7), y-7, 10, rl.White)
	}
}

func DrawXAxis() {
	xAxisPoints := GenerateAxisPoints(
		float64(mockData[0].Timestamp.UnixMicro()),
		float64(mockData[len(mockData)-1].Timestamp.UnixMicro()),
		numPointsOnXAxis,
	)
	rl.DrawLine(winMargin, winHeight-winMargin/2, winWidth-winMargin, winHeight-winMargin/2, rl.White)

	for _, point := range xAxisPoints {
		// draw the point
		x := int32(MapRange(
			point,
			float64(mockData[0].Timestamp.UnixMicro()),
			float64(mockData[len(mockData)-1].Timestamp.UnixMicro()),
			float64(winMargin),
			float64(winWidth-winMargin),
			true,
		))
		rl.DrawLine(x, winHeight-winMargin/2-5, x, winHeight-winMargin/2+5, rl.White)
		label := fmt.Sprintf("%v", time.UnixMicro(int64(point)).Format("2006-01-02 15:04:05.000000"))
		rl.DrawText(label, x-10, winHeight-winMargin/2+10, 10, rl.White)
	}
}
