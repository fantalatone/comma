package util

import (
	"gocomma/types"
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
		Name:          data.Section("application").Key("config/name").MustString(""),
		EngineVersion: features[0],
		AbsolutePath:  project_directory,
	}
}

func ParseEngine(engine_path string) *types.Engine {

	engine_path = strings.ReplaceAll(path.Clean(engine_path), "\\", "/")
	engine_name := path.Base(engine_path)

	regex := regexp.MustCompile(`([0-9]+(\.[0-9]+)+)`)
	version := regex.FindString(engine_name)

	mono := strings.Contains(engine_name, "mono")

	return &types.Engine{
		Name:         "Godot " + version,
		Version:      version,
		AbsolutePath: engine_path,
		MonoSupport:  mono,
	}
}
