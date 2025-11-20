package main

import (
	"log"
	"pixels/engine"
	"pixels/game"
	"pixels/scenes"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {

	window := game.NewWindow(int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight()))

	game.CurrentGame = &game.GameData{
		Window: window,
	}

	rl.InitWindow(window.Width, window.Height, "Pixels")
	defer rl.CloseWindow()

	rl.SetTargetFPS(120)

	font := rl.LoadFontEx("assets/fonts/monogram.ttf", 192, nil, 0)
	rl.SetTextureFilter(font.Texture, rl.FilterBilinear)

	if font.Texture.Height != 0 {
		log.Println("-- font loaded successfully")
	}

	game.CurrentGame.Font = font

	engine.ChangeScene(&scenes.MenuScene{})

	for !rl.WindowShouldClose() {
		rl.BeginDrawing()

		rl.ClearBackground(rl.Black)

		engine.UpdateCurrentScene()
		engine.DrawCurrentScene()

		rl.EndDrawing()
	}
}
