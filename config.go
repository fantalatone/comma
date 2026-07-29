package main

import (
	"fmt"

	"gopkg.in/ini.v1"
)

// Config struct
type Config struct {
	test_config_value string
}

func LoadConfig() *Config {

	ini.PrettyFormat = false

	cfg, err := ini.Load("config.ini")

	if err != nil {
		fmt.Printf("Couldn't find the config.ini, so creating new one")

		cfg = CreateConfig()
	}

	return &Config{
		test_config_value: cfg.Section("config").Key("test_config_value").String(),
	}
}

func CreateConfig() *ini.File {

	cfg := ini.Empty()
	cfg.Section("").Comment = "gocomma configuration file"
	cfg.SaveTo("config.ini")

	return cfg
}
