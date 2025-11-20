package game

import rl "github.com/gen2brain/raylib-go/raylib"

type Window struct {
	Width        int32
	Height       int32
	TargetWidth  int32
	TargetHeight int32
}

func NewWindow(width, height int32) *Window {
	return &Window{
		Width:        width,
		Height:       height,
		TargetWidth:  640,
		TargetHeight: 360,
	}
}

type GameData struct {
	Window *Window
	Font   rl.Font
}

var CurrentGame *GameData
