package cec

import "fmt"

type Config struct {
	Port                 int
	CecDevice            string
	CecAdapterType       string
	TargetLogicalAddress int
	AdminToken           string
	Scenes               []Scene
}

type Scene struct {
	Name    string
	Command string
}

type CommandBuilder func(config *Config) []string

var COMMANDS = map[string]CommandBuilder{
	"POWER_ON": func(config *Config) []string {
		return []string{
			"-d", config.CecDevice,
			"--to", fmt.Sprintf("%d", config.TargetLogicalAddress),
			"--image-view-on",
		}
	},
	"POWER_OFF": func(config *Config) []string {
		return []string{
			"-d", config.CecDevice,
			"--to", fmt.Sprintf("%d", config.TargetLogicalAddress),
			"--standby",
		}
	},
	"INPUT_1": func(config *Config) []string {
		return []string{
			"-d", config.CecDevice,
			"--to", fmt.Sprintf("%d", config.TargetLogicalAddress),
			"--active-source", "phys-addr=1.0.0.0",
		}
	},
}
