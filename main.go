package main

import (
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

	for !rl.WindowShouldClose() {
		winHeight = int32(rl.GetScreenHeight())
		winWidth = int32(rl.GetScreenWidth())
		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)
		DrawCandleSticks(mockData)
		DrawYAxis()
		DrawXAxis()
		rl.EndDrawing()
	}
}
