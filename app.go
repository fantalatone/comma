package main

import (
	"context"
	"fmt"
	"os"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) IsSetupDone() bool {
	return config.setup
}

func (a *App) SelectDirectory() string {
	dir, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{})

	if err != nil {
		fmt.Printf("Something went wrong")
	}

	config.projects_directory = dir
	config.setup = true
	return dir
}

func (a *App) RetrieveProjects() []string {

	entries, err := os.ReadDir(config.projects_directory)
	if err != nil {
		fmt.Printf("Something went wrong")
	}

	directories := []string{}

	for _, e := range entries {
		directories = append(directories, e.Name())
	}
	return directories
}
