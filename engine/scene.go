package engine

import rl "github.com/gen2brain/raylib-go/raylib"

type Scene interface {
	Init()   // called once when scene is loaded
	Update() // called every frame
	Draw()   // called every frame
	Unload() // cleanup
}

// scene manager
const TransitionDuration = 0.5

type TransitionDirection int

const (
	TransitionNone TransitionDirection = iota
	TransitionLeft
	TransitionRight
	TransitionTop
	TransitionBottom
)

var (
	currentScene    Scene
	nextScene       Scene
	isTransitioning bool
	transProgress   float32
	transDirection  TransitionDirection
)

type positionSetter interface {
	SetPosition(x, y float32)
}
type positionGetter interface {
	GetPosition() (x, y float32)
}

func ChangeScene(newScene Scene, direction ...TransitionDirection) {
	dir := TransitionNone
	if len(direction) > 0 {
		dir = direction[0]
	}

	if currentScene == nil || dir == TransitionNone {
		if currentScene != nil {
			currentScene.Unload()
		}

		currentScene = newScene
		if ps, ok := currentScene.(positionSetter); ok {
			ps.SetPosition(0, 0)
		}
		currentScene.Init()
		return
	}

	nextScene = newScene
	nextScene.Init()

	screenW := float32(rl.GetScreenWidth())
	screenH := float32(rl.GetScreenHeight())

	if ps, ok := nextScene.(positionSetter); ok {
		switch dir {
		case TransitionLeft:
			ps.SetPosition(screenW, 0)
		case TransitionRight:
			ps.SetPosition(-screenW, 0)
		case TransitionTop:
			ps.SetPosition(0, screenH)
		case TransitionBottom:
			ps.SetPosition(0, -screenH)
		default:
			ps.SetPosition(0, 0)
		}
	}

	isTransitioning = true
	transProgress = 0.0
	transDirection = dir
}

func UpdateCurrentScene() {
	dt := rl.GetFrameTime()

	if isTransitioning {
		transProgress += dt / TransitionDuration
		if transProgress >= 1.0 {
			applyTransitionPositions(1.0)
			finishTransition()
			return
		}

		applyTransitionPositions(transProgress)

		if currentScene != nil {
			currentScene.Update()
		}
		if nextScene != nil {
			nextScene.Update()
		}
	} else {
		if currentScene != nil {
			currentScene.Update()
		}
	}
}

func applyTransitionPositions(t float32) {
	screenW := float32(rl.GetScreenWidth())
	screenH := float32(rl.GetScreenHeight())

	switch transDirection {
	case TransitionLeft:
		cx := -t * screenW
		nx := (1.0 - t) * screenW
		if ps, ok := currentScene.(positionSetter); ok {
			ps.SetPosition(cx, 0)
		}
		if ps, ok := nextScene.(positionSetter); ok {
			ps.SetPosition(nx, 0)
		}
	case TransitionRight:
		cx := t * screenW
		nx := -screenW + t*screenW // (t-1)*screenW
		if ps, ok := currentScene.(positionSetter); ok {
			ps.SetPosition(cx, 0)
		}
		if ps, ok := nextScene.(positionSetter); ok {
			ps.SetPosition(nx, 0)
		}
	case TransitionTop:
		cy := -t * screenH
		ny := (1.0 - t) * screenH
		if ps, ok := currentScene.(positionSetter); ok {
			ps.SetPosition(0, cy)
		}
		if ps, ok := nextScene.(positionSetter); ok {
			ps.SetPosition(0, ny)
		}
	case TransitionBottom:
		cy := t * screenH
		ny := -screenH + t*screenH
		if ps, ok := currentScene.(positionSetter); ok {
			ps.SetPosition(0, cy)
		}
		if ps, ok := nextScene.(positionSetter); ok {
			ps.SetPosition(0, ny)
		}
	default:
		// no movement
		if ps, ok := currentScene.(positionSetter); ok {
			ps.SetPosition(0, 0)
		}
		if ps, ok := nextScene.(positionSetter); ok {
			ps.SetPosition(0, 0)
		}
	}
}

func finishTransition() {
	isTransitioning = false
	transProgress = 0

	if currentScene != nil {
		currentScene.Unload()
	}

	currentScene = nextScene
	nextScene = nil

	if ps, ok := currentScene.(positionSetter); ok {
		ps.SetPosition(0, 0)
	}
}

func DrawCurrentScene() {
	getPos := func(s Scene) (float32, float32) {
		if s == nil {
			return 0, 0
		}
		if pg, ok := s.(positionGetter); ok {
			x, y := pg.GetPosition()
			return x, y
		}
		return 0, 0
	}

	drawWithOffset := func(s Scene, offsetX, offsetY float32) {
		if s == nil {
			return
		}
		camera := rl.Camera2D{
			Target:   rl.Vector2{X: -offsetX, Y: -offsetY},
			Offset:   rl.Vector2{X: 0, Y: 0},
			Zoom:     1,
			Rotation: 0,
		}
		rl.BeginMode2D(camera)
		s.Draw()
		rl.EndMode2D()
	}

	if isTransitioning && nextScene != nil {
		cx, cy := getPos(currentScene)
		nx, ny := getPos(nextScene)

		drawWithOffset(currentScene, cx, cy)
		drawWithOffset(nextScene, nx, ny)
		return
	}

	if currentScene != nil {
		cx, cy := getPos(currentScene)
		drawWithOffset(currentScene, cx, cy)
	}
}

type BaseScene struct {
	X, Y float32
}

func (b *BaseScene) SetPosition(x, y float32) {
	b.X = x
	b.Y = y
}

func (b *BaseScene) GetPosition() (x, y float32) {
	return b.X, b.Y
}
