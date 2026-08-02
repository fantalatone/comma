package types

type Engine struct {
	Name         string // ex. Godot 4.7.1
	Version      string // ex. 4.7.1
	Mono         bool
	AbsolutePath string
}

type Project struct {
	Name         string // ex. My Godot Game
	Engine       string // ex. Godot 4.5 Mono
	AbsolutePath string
}
