package main

import (
	"fmt"

	"gopkg.in/ini.v1"
)

// Config struct
type Config struct {
	setup bool

	projects_directory string
}

func LoadConfig() *Config {

	ini.PrettyFormat = false

	cfg, err := ini.Load("config.ini")

	if err != nil {
		fmt.Printf("Couldn't find the config.ini, so creating new one")

		cfg = CreateConfig()
	}

	return &Config{
		setup:              cfg.Section("").Key("setup").MustBool(),
		projects_directory: cfg.Section("config").Key("projects_directory").String(),
	}
}

func CreateConfig() *ini.File {

	cfg := ini.Empty()
	cfg.Section("").Comment = "gocomma configuration file"
	cfg.SaveTo("config.ini")

	return cfg
}
