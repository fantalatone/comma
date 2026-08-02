package util

import (
	"comma/types"
	"path"
	"regexp"
	"strings"

	"gopkg.in/ini.v1"
)

func ParseProject(project_directory string) *types.Project {

	loadOptions := ini.LoadOptions{}
	loadOptions.UnparseableSections = []string{"file_customization", "input"}
	data, err := ini.LoadSources(loadOptions, path.Join(project_directory, "project.godot"))

	if err != nil {
		println("Error:", err.Error())
	}

	rawFeatures := data.Section("application").Key("config/features").MustString("")
	rawFeatures = rawFeatures[19 : len(rawFeatures)-2]

	features := strings.Split(rawFeatures, "\", \"")

	return &types.Project{
		Name:         data.Section("application").Key("config/name").MustString(""),
		Engine:       getEngineName(features[0], data.HasSection("dotnet")),
		AbsolutePath: project_directory,
	}
}

func ParseEngine(engine_path string) *types.Engine {

	engine_path = path.Clean(engine_path)

	engine_name := path.Base(engine_path)

	regex := regexp.MustCompile(`([0-9]+(\.[0-9]+)+)`)
	version := regex.FindString(engine_name)

	mono := strings.Contains(engine_name, "mono")

	return &types.Engine{
		Name:         getEngineName(version, mono),
		Version:      version,
		AbsolutePath: engine_path,
		Mono:         mono,
	}
}

func getEngineName(version string, mono bool) string {
	name := "Godot " + version
	if mono {
		name += " Mono"
	}
	return name
}
