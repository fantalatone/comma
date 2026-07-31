package main

import (
	"context"
	"fmt"
	"os"
	"path"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func newApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) IsConfigValid() bool {
	return checkConfigValidity()
}

func (a *App) GetProjectsDirectory() string {
	return config.projects_directory
}

func (a *App) GetEnginesDirectory() string {
	return config.engines_directory
}

func (a *App) ChooseDirectory() string {
	dir, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{})

	if err != nil {
		fmt.Printf("Something went wrong")
	}

	return dir
}

func (a *App) RetrieveProjects() []string {

	entries, err := os.ReadDir(config.projects_directory)
	if err != nil {
		fmt.Printf("Something went wrong")
	}

	directories := []string{}

	for _, e := range entries {

		path_to_project := path.Join(config.projects_directory, e.Name())

		_, err = os.Stat(path.Join(path_to_project, "project.godot"))
		if err == nil {
			directories = append(directories, e.Name())
		}
	}
	return directories
}

func (a *App) OpenProject(project string) {
	path_to_project := path.Join(config.projects_directory, project)

	println(path_to_project)
}
