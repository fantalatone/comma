package app

import (
	"context"
	"gocomma/types"
	"gocomma/util"
	"os"
	"path"
)

// App struct
type App struct {
	ctx context.Context

	config   *Config
	engines  map[string]*types.Engine
	projects map[string]*types.Project
}

func CreateApp() *App {
	return &App{
		engines:  make(map[string]*types.Engine, 0),
		projects: make(map[string]*types.Project, 0),
	}
}

func (app *App) Startup(ctx context.Context) {
	app.ctx = ctx

	app.config = LoadConfig()
	app.LoadProjects()
	app.LoadEngines()
}

func (app *App) LoadProjects() {
	entries, err := os.ReadDir(app.config.projects_directory)

	if err != nil {
		println("Something went wrong")
	}

	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		project_path := path.Join(app.config.projects_directory, e.Name())

		_, err = os.Stat(path.Join(project_path, "project.godot"))
		if err != nil {
			continue
		}

		project_entry := util.ParseProject(project_path)
		app.projects[project_entry.Name] = project_entry
	}
}

func (app *App) LoadEngines() {
	entries, err := os.ReadDir(app.config.engines_directory)

	if err != nil {
		println("Something went wrong")
	}

	for _, e := range entries {

		engine_path := path.Join(app.config.engines_directory, e.Name())

		engine_entry := util.ParseEngine(engine_path)
		engine_key := engine_entry.Version
		if engine_entry.MonoSupport {
			engine_key += "-Mono"
		}
		app.engines[engine_key] = engine_entry
	}
}
