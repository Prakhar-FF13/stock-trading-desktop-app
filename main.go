package main

import (
	"math/rand"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// related to window
var winWidth int32 = 800
var winHeight int32 = 600
var winMargin int32 = 200

// ohlc data (mock or from somewhere)
type OHLC struct {
	Open, High, Low, Close float64
	Timestamp              time.Time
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

func main() {
	rl.SetConfigFlags(rl.FlagWindowResizable)
	rl.InitWindow(winWidth, winHeight, "Trading Chart")
	defer rl.CloseWindow()

	// Calculate initial scroll offset so we start at the rightmost position
	step := float32(distanceBetweenCandles) + float32(widthOfEachCandle)
	totalWidth := float32(len(mockData)) * step
	maxScroll := totalWidth - float32(winWidth-2*winMargin)
	if maxScroll < 0 {
		maxScroll = 0
	}
	chartScrollOffset = maxScroll
	targetScrollOffset = maxScroll
	followNewCandles = true

	go func() {
		for {
			min, max := -20, 20
			num := float64(rand.Intn(max-min+1) + min)
			// ✅ Check BEFORE adding a new candle whether we are at end
			wasAtEnd := AtEndOfChart(len(mockData), step, winWidth)
			// use rand to generate random OHLC data
			mockData = append(mockData, OHLC{
				Open:      mockData[len(mockData)-1].Close,
				High:      mockData[len(mockData)-1].Close + num,
				Low:       mockData[len(mockData)-1].Close - num,
				Close:     mockData[len(mockData)-1].Close + num/2,
				Timestamp: time.Now(),
			})
			// ✅ Auto-scroll only if we were already at the end
			if wasAtEnd {
				followNewCandles = true
				UpdateTargetScroll(step, int32(len(mockData)))
			}
			time.Sleep(1 * time.Second)
		}
	}()

	for !rl.WindowShouldClose() {
		winHeight = int32(rl.GetScreenHeight())
		winWidth = int32(rl.GetScreenWidth())
		dt := rl.GetFrameTime()         // 1️⃣ calculate delta time
		wheel := rl.GetMouseWheelMove() // returns float32, may be fractional
		if wheel != 0 {
			// Multiply by a scroll sensitivity constant
			scrollDelta := -wheel * 50 // tune 50 → higher = faster scroll
			UpdateTargetScroll(scrollDelta, int32(len(mockData)))
			if scrollDelta > 0 {
				followNewCandles = false
			}

			// If user scrolls right and reaches the end, enable follow again
			if AtEndOfChart(len(mockData), float32(distanceBetweenCandles)+float32(widthOfEachCandle), winWidth) {
				followNewCandles = true
			}
		}
		UpdateScroll(dt)
		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)
		DrawCandleSticks(mockData)
		DrawYAxis()
		DrawXAxis()
		rl.EndDrawing()
	}
}
