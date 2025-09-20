package main

import (
	"fmt"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var numPointsOnXAxis float64 = 4
var numPointsOnYAxis float64 = 4

func GenerateAxisPoints(low, high, numPoints float64) []float64 {
	var points []float64
	if low == high {
		points = append(points, low)
		return points
	}

	rangeSpan := high - low
	if numPoints <= 1 {
		points = append(points, low, high)
		return points
	}

	step := rangeSpan / (numPoints - 1)
	for i := 0; i < int(numPoints); i++ {
		points = append(points, low+step*float64(i))
	}
	return points
}

func formatPriceForYAxis(value float64, rangeSpan float64) string {
	switch {
	case rangeSpan < 1:
		return fmt.Sprintf("%.4f", value)
	case rangeSpan < 100:
		return fmt.Sprintf("%.2f", value)
	default:
		return fmt.Sprintf("%.0f", value)
	}
}

func DrawYAxis() {
	rangeSpan := currentVisibleMaxHigh - currentVisibleMinLow
	yAxisPoints := GenerateAxisPoints(currentVisibleMinLow, currentVisibleMaxHigh, numPointsOnYAxis)

	rl.DrawLine(winMargin/2, winMargin, winMargin/2, winHeight-winMargin, rl.Black)

	for _, point := range yAxisPoints {
		y := int32(MapRange(
			point,
			currentVisibleMinLow,
			currentVisibleMaxHigh,
			0,
			float64(winHeight-2*winMargin),
			true,
		))
		y += winMargin

		label := formatPriceForYAxis(point, rangeSpan)
		rl.DrawLine(winMargin/2-5, y, winMargin/2+5, y, rl.Black)
		rl.DrawText(label, winMargin/2-10-int32(len(label)*7), y-7, 10, rl.Black)
	}
}

func formatTimeForXAxis(t time.Time, totalVisibleDuration time.Duration) string {
	switch {
	case totalVisibleDuration < time.Minute:
		// Show seconds and millis when very zoomed in
		return t.Format("15:04:05.000")
	case totalVisibleDuration < time.Hour:
		// Show minute and second
		return t.Format("15:04:05")
	case totalVisibleDuration < 24*time.Hour:
		// Show hour and minute
		return t.Format("15:04")
	default:
		// Show date + hour for larger ranges
		return t.Format("Jan 02 15:04")
	}
}

func DrawXAxis() {
	totalVisibleDuration := maxVisibleTimestamp.Sub(minVisibleTimestamp)

	xAxisPoints := GenerateAxisPoints(
		float64(minVisibleTimestamp.UnixMicro()),
		float64(maxVisibleTimestamp.UnixMicro()),
		numPointsOnXAxis,
	)

	rl.DrawLine(winMargin, winHeight-winMargin/2, winWidth-winMargin, winHeight-winMargin/2, rl.Black)

	for _, point := range xAxisPoints {
		x := int32(MapRange(
			point,
			float64(minVisibleTimestamp.UnixMicro()),
			float64(maxVisibleTimestamp.UnixMicro()),
			float64(winMargin),
			float64(winWidth-winMargin),
			false,
		))
		t := time.UnixMicro(int64(point))
		label := formatTimeForXAxis(t, totalVisibleDuration)

		rl.DrawLine(x, winHeight-winMargin/2-5, x, winHeight-winMargin/2+5, rl.Black)
		rl.DrawText(label, x-int32(len(label)*3), winHeight-winMargin/2+10, 10, rl.Black)
	}
}

func DrawHorizontalGridLines() {
	yAxisPoints := GenerateAxisPoints(currentVisibleMinLow, currentVisibleMaxHigh, numPointsOnYAxis)

	for _, point := range yAxisPoints {
		y := int32(MapRange(
			point,
			currentVisibleMinLow,
			currentVisibleMaxHigh,
			0,
			float64(winHeight-2*winMargin),
			true,
		))
		y += winMargin

		// Draw line from left margin (or a bit before) to right chart edge
		rl.DrawLine(winMargin/2, y, winWidth-winMargin, y, rl.NewColor(100, 100, 100, 80))
	}
}

func DrawVerticalGridLines() {
	xAxisPoints := GenerateAxisPoints(
		float64(minVisibleTimestamp.UnixMicro()),
		float64(maxVisibleTimestamp.UnixMicro()),
		numPointsOnXAxis,
	)

	for _, point := range xAxisPoints {
		x := int32(MapRange(
			point,
			float64(minVisibleTimestamp.UnixMicro()),
			float64(maxVisibleTimestamp.UnixMicro()),
			float64(winMargin),
			float64(winWidth-winMargin),
			false,
		))

		// Draw line from top chart area to bottom (including X-axis)
		rl.DrawLine(x, winMargin, x, winHeight-winMargin/2, rl.NewColor(100, 100, 100, 80))
	}
}
