package engine

type Scene interface {
	Init()   // called once when scene is loaded
	Update() // called every frame
	Draw()   // called every frame
	Unload() // cleanup
}

// scene manager

var currentScene Scene

func ChangeScene(newScene Scene) {
	if currentScene != nil {
		currentScene.Unload()
	}
	currentScene = newScene
	currentScene.Init()
}

func UpdateCurrentScene() {
	if currentScene != nil {
		currentScene.Update()
	}
}

func DrawCurrentScene() {
	if currentScene != nil {
		currentScene.Draw()
	}
}
