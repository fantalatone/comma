package main

import (
	"gopkg.in/ini.v1"
)

// Config struct
type Config struct {
	config_version int

	projects_directory string
	engines_directory  string
}

func loadConfig() *Config {
	ini.PrettyFormat = false

	data, err := ini.Load("./config.ini")

	if err != nil {
		println("Error:", err.Error())
		return createDefaultConfig()
	}

	config := &Config{
		config_version: data.Section("").Key("config_version").MustInt(),

		projects_directory: data.Section("application").Key("projects_directory").MustString(""),
		engines_directory:  data.Section("application").Key("engines_directory").MustString(""),
	}

	return config
}

func createDefaultConfig() *Config {

	config := &Config{
		config_version: 1,

		projects_directory: "",
		engines_directory:  "",
	}

	data := ini.Empty()
	data.Section("").Comment = "gocomma config file"
	data.Section("").Key("config_version").SetValue("1")
	data.Section("application").Key("projects_directory").SetValue("")
	data.Section("application").Key("engines_directory").SetValue("")

	err := data.SaveTo("./config.ini")

	if err != nil {
		println("Error:", err.Error())
	}

	return config
}

func checkConfigValidity() bool {
	return (config.engines_directory == "" || config.projects_directory == "")
}
