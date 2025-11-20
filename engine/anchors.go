package engine

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type Anchor int

const (
	TopLeft Anchor = iota
	TopRight
	BottomLeft
	BottomRight
	Center
	CenterLeft
	CenterRight
	TopCenter
	BottomCenter
)

func AnchorPositionOnScreen(anchor Anchor, objWidth, objHeight int32) rl.Vector2 {
	var screenWidth = int32(rl.GetScreenWidth())
	var screenHeight = int32(rl.GetScreenHeight())

	anchorpos := AnchorPosition(anchor, rl.Vector2{X: float32(objWidth), Y: float32(objHeight)}, rl.Vector2{X: 0, Y: 0}, rl.Vector2{X: float32(screenWidth), Y: float32(screenHeight)})

	return anchorpos
}

func AnchorPosition(anchor Anchor, objSize rl.Vector2, squareStart rl.Vector2, squareSize rl.Vector2) rl.Vector2 {

	switch anchor {
	case TopLeft:
		return rl.Vector2{
			X: squareStart.X,
			Y: squareStart.Y,
		}
	case TopRight:
		return rl.Vector2{
			X: squareStart.X + squareSize.X - objSize.X,
			Y: squareStart.Y,
		}
	case BottomLeft:
		return rl.Vector2{
			X: squareStart.X,
			Y: squareStart.Y + squareSize.Y - objSize.Y,
		}
	case BottomRight:
		return rl.Vector2{
			X: squareStart.X + squareSize.X - objSize.X,
			Y: squareStart.Y + squareSize.Y - objSize.Y,
		}
	case Center:
		return rl.Vector2{
			X: squareStart.X + (squareSize.X / 2) - (objSize.X / 2),
			Y: squareStart.Y + (squareSize.Y / 2) - (objSize.Y / 2),
		}
	case CenterLeft:
		return rl.Vector2{
			X: squareStart.X,
			Y: squareStart.Y + (squareSize.Y / 2) - (objSize.Y / 2),
		}
	case CenterRight:
		return rl.Vector2{
			X: squareStart.X + squareSize.X - objSize.X,
			Y: squareStart.Y + (squareSize.Y / 2) - (objSize.Y / 2),
		}
	case TopCenter:
		return rl.Vector2{
			X: squareStart.X + (squareSize.X / 2) - (objSize.X / 2),
			Y: squareStart.Y,
		}
	case BottomCenter:
		return rl.Vector2{
			X: squareStart.X + (squareSize.X / 2) - (objSize.X / 2),
			Y: squareStart.Y + squareSize.Y - objSize.Y,
		}
	default:
		return rl.Vector2{
			X: squareStart.X,
			Y: squareStart.Y,
		}
	}
}
