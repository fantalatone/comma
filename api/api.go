package api

import (
	"comma/app"
)

type API struct {
	App *app.App
}

func (api *API) RetrieveProjects() []string {
	keys := make([]string, 0, len(api.App.Projects))

	for k := range api.App.Projects {
		keys = append(keys, k)
	}

	return keys
}

func (api *API) RetrieveEngines() []string {
	names := make([]string, 0, len(api.App.Engines))

	for _, v := range api.App.Engines {
		names = append(names, v.Name)
	}

	return names
}

func (api *API) OpenProject(project string) {
	api.App.OpenProject(project, api.App.Projects[project].Engine)
}
