package types

type Engine struct {
	Name         string // ex. Godot 4.7.1
	Version      string // ex. 4.7.1
	AbsolutePath string
	MonoSupport  bool
}

type Project struct {
	Name          string // ex. My Godot Game
	EngineVersion string // ex. 4.7.1
	AbsolutePath  string
}
