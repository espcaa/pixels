package scenes

import rl "github.com/gen2brain/raylib-go/raylib"

type GameScene struct{}

func (m *GameScene) Init() {}

func (m *GameScene) Unload() {}

func (m *GameScene) Update() {
}

func (m *GameScene) Draw() {
	rl.DrawText("GAAAAME", 100, 100, 20, rl.White)
}
