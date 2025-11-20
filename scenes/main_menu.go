package scenes

import (
	"log"
	"pixels/engine"
	"pixels/game"
	"pixels/ui"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type MenuScene struct {
	Buttons       []*ui.Button
	FocusedButton int
}

func (m *MenuScene) Init() {

	log.Println("-- initializing buttons with font:", game.CurrentGame.Font)

	rl.DrawRectangle(0, 0, 640, 360, rl.DarkGray)
	m.Buttons = []*ui.Button{
		ui.NewButton("Start Game", game.CurrentGame.Font, 48, 300, 100, rl.Black, rl.White, engine.Center, rl.Vector2{}),
		ui.NewButton("Exit", game.CurrentGame.Font, 32, 200, 50, rl.Black, rl.White, engine.Center, rl.Vector2{}),
	}
	m.FocusedButton = 0
}

func (m *MenuScene) Unload() {}

func (m *MenuScene) Update() {
	if rl.IsKeyDown(rl.KeyEnter) {
		switch m.FocusedButton {
		case 0:
			engine.ChangeScene(&GameScene{})
		case 1:
			rl.CloseWindow()
		}
	}
	if rl.IsKeyPressed(rl.KeyDown) {
		m.FocusedButton++
		if m.FocusedButton >= len(m.Buttons) {
			m.FocusedButton = 0
		}
	}
	if rl.IsKeyPressed(rl.KeyUp) {
		m.FocusedButton--
		if m.FocusedButton < 0 {
			m.FocusedButton = len(m.Buttons) - 1
		}
	}
}

func (m *MenuScene) Draw() {

	for i, button := range m.Buttons {

		offset := rl.Vector2{
			X: 120,
			Y: float32((i-len(m.Buttons)/2)*70) - float32(len(m.Buttons)*50) - 70,
		}
		position := engine.AnchorPositionOnScreen(engine.BottomLeft, button.Width, button.Height)

		button.Position = rl.Vector2{
			X: position.X + offset.X,
			Y: position.Y + offset.Y,
		}

		if i == m.FocusedButton {
			button.Selected = true
		} else {
			button.Selected = false
		}

		button.Draw()
	}

	var title_offset = rl.Vector2{
		X: 120,
		Y: 100,
	}
	var title_pos = engine.AnchorPositionOnScreen(engine.TopLeft, 400, 50)

	x := int32(title_pos.X + title_offset.X)
	y := int32(title_pos.Y + title_offset.Y)

	rl.DrawTextEx(game.CurrentGame.Font, "Pixels", rl.Vector2{
		X: float32(x),
		Y: float32(y),
	}, 192, 0, rl.White)
}
