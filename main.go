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
var followNewCandles = true

// ohlc data (mock or from somewhere)
type OHLC struct {
	Open, High, Low, Close float64
	Timestamp              time.Time
}

var mockData []OHLC

func generateMockData() {
	go func() {
		rng := rand.New(rand.NewSource(time.Now().UnixNano()))

		for {
			if len(mockData) == 0 {
				// Add a random initial candle
				open := 100.0 + rng.Float64()*10
				high := open + rng.Float64()*10
				low := open - rng.Float64()*10
				if low > high {
					low, high = high, low
				}
				close := low + rng.Float64()*(high-low)
				mockData = append(mockData, OHLC{
					Open:      open,
					High:      high,
					Low:       low,
					Close:     close,
					Timestamp: time.Now(),
				})
				updateSMA()
				updateEMA(mockData[0])
				continue
			}

			lastClose := mockData[len(mockData)-1].Close

			// Random price movement range
			change := rng.Float64()*10 - 5 // random between -5 and +5
			open := lastClose + change

			// Pick high and low with small random wicks
			high := open + rng.Float64()*10
			low := open - rng.Float64()*10
			if low > high {
				low, high = high, low // swap to ensure low < high
			}

			// Close somewhere between low and high
			close := low + rng.Float64()*(high-low)

			step := GetStep()
			wasAtEnd := AtEndOfChart(len(mockData), winWidth)

			AddNewCandle(OHLC{
				Open:      open,
				High:      high,
				Low:       low,
				Close:     close,
				Timestamp: time.Now(),
			})

			if wasAtEnd {
				followNewCandles = true
				UpdateTargetScroll(step, int32(len(mockData)))
			}
			time.Sleep(1 * time.Second)
		}
	}()
}

func AddNewCandle(c OHLC) {
	mockData = append(mockData, c)
	updateSMA()
	updateEMA(c)
	updateBB()
}

func UpdateScrollAndZoom() {
	winHeight = int32(rl.GetScreenHeight())
	winWidth = int32(rl.GetScreenWidth())
	dt := rl.GetFrameTime()

	wheel := rl.GetMouseWheelMove()
	mouseX := rl.GetMouseX()
	if wheel != 0 {
		if rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl) {
			ZoomAt(mouseX, wheel, int32(len(mockData)))
		} else {
			scrollDelta := -wheel * 50
			UpdateTargetScroll(scrollDelta, int32(len(mockData)))
			if scrollDelta > 0 {
				followNewCandles = false
			}
			if AtEndOfChart(len(mockData), winWidth) {
				followNewCandles = true
			}
		}
	}

	UpdateScroll(dt)
}

func main() {
	rl.SetConfigFlags(rl.FlagWindowResizable)
	rl.InitWindow(winWidth, winHeight, "Trading Chart with Zoom & Smooth Scroll")
	defer rl.CloseWindow()

	generateMockData()

	for !rl.WindowShouldClose() {
		UpdateScrollAndZoom()
		HandleIndicatorLegendClicks()
		rl.BeginDrawing()
		rl.ClearBackground(rl.White)
		DrawHorizontalGridLines()
		DrawVerticalGridLines()
		DrawCandleSticks(mockData)
		DrawXAxis()
		DrawYAxis()
		rl.EndDrawing()
	}
}
