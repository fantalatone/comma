package app

import (
	"comma/types"
	"comma/util"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path"
	"runtime"
	"strings"
	"syscall"
)

// App struct
type App struct {
	ctx context.Context

	Config   *Config
	Engines  map[string]*types.Engine
	Projects map[string]*types.Project
}

func CreateApp() *App {
	return &App{
		Engines:  make(map[string]*types.Engine, 0),
		Projects: make(map[string]*types.Project, 0),
	}
}

func (app *App) Startup(ctx context.Context) {
	app.ctx = ctx

	app.Config = LoadConfig()
	app.LoadProjects()
	app.LoadEngines()
}

func (app *App) LoadProjects() {
	entries, err := os.ReadDir(app.Config.projects_directory)

	if err != nil {
		println("Something went wrong")
	}

	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		project_path := path.Join(app.Config.projects_directory, e.Name())

		_, err = os.Stat(path.Join(project_path, "project.godot"))
		if err != nil {
			continue
		}

		project_entry := util.ParseProject(project_path)
		app.Projects[project_entry.Name] = project_entry
	}
}

func (app *App) LoadEngines() {
	entries, err := os.ReadDir(app.Config.engines_directory)

	if err != nil {
		println("Something went wrong")
	}

	for _, e := range entries {

		if e.IsDir() || strings.Contains(e.Name(), "console") {
			continue
		}
		engine_path := path.Join(app.Config.engines_directory, e.Name())

		engine_entry := util.ParseEngine(engine_path)
		app.Engines[engine_entry.Name] = engine_entry
	}
}

func (app *App) OpenProject(project string, engine string) {

	var cmd *exec.Cmd

	project_path := app.Projects[project].AbsolutePath
	engine_path := app.Engines[engine].AbsolutePath

	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd.exe")
		cmd.SysProcAttr = &syscall.SysProcAttr{
			CmdLine: fmt.Sprintf(`/c ""%s" --editor --path "%s""`, engine_path, project_path),
		}
	default:
		cmd = exec.Command(engine_path, "--editor", "--path", project_path)
	}

	err := cmd.Run()
	if err != nil {
		println(err)
	}
}
