package ui

import (
	"pixels/engine"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var outline_size int32 = 4

type Button struct {
	Text       string
	Font       rl.Font
	FontSize   float32
	Selected   bool
	Width      int32
	Height     int32
	BgColor    rl.Color
	TextColor  rl.Color
	TextAnchor engine.Anchor
	Position   rl.Vector2
}

func NewButton(text string, font rl.Font, font_size int32, width, height int32, bgColor, textColor rl.Color, textAnchor engine.Anchor, position rl.Vector2) *Button {
	return &Button{
		Text:       text,
		Font:       font,
		Width:      width,
		Height:     height,
		BgColor:    bgColor,
		TextColor:  textColor,
		TextAnchor: textAnchor,
		FontSize:   float32(font_size),
		Selected:   false,
	}
}

func (b *Button) Draw() {
	println("currentfont is", b.Font.BaseSize)
	// draw the box

	if !b.Selected {
		rl.DrawRectangle(int32(b.Position.X)-outline_size, int32(b.Position.Y)-outline_size, b.Width+(outline_size*2), b.Height+(outline_size*2), b.TextColor)
		rl.DrawRectangle(int32(b.Position.X), int32(b.Position.Y), b.Width, b.Height, b.BgColor)
	} else {
		rl.DrawRectangle(int32(b.Position.X)-outline_size, int32(b.Position.Y)-outline_size, b.Width+(outline_size*2), b.Height+(outline_size*2), b.TextColor)
	}

	var text_color = b.TextColor
	if b.Selected {
		text_color = b.BgColor
	}

	// draw the text
	var text_pos = engine.AnchorPosition(b.TextAnchor, rl.MeasureTextEx(b.Font, b.Text, b.FontSize, 1), rl.Vector2{X: float32(int32(b.Position.X)), Y: float32(int32(b.Position.Y))}, rl.Vector2{X: float32(b.Width), Y: float32(b.Height)})

	rl.DrawTextEx(b.Font, b.Text, text_pos, b.FontSize, 1, text_color)
}
