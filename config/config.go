package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Instances []ObsInstance `yaml:"instances"`
	Influx    InfluxConfig  `yaml:"influx"`
}

type InfluxConfig struct {
	Address string `yaml:"address"`
	Token   string `yaml:"token"`
	Org     string `yaml:"org"`
	Bucket  string `yaml:"bucket"`
}

type ObsInstance struct {
	Name     string `yaml:"name"`
	Address  string `yaml:"address"`
	Password string `yaml:"password"`
}

func ReadConfig(filename string) (Config, error) {
	out := Config{}
	data, err := os.ReadFile(filename)
	if err != nil {
		return out, fmt.Errorf("could not open config file: %w", err)
	}
	err = yaml.Unmarshal(data, &out)
	if err != nil {
		return out, fmt.Errorf("could not parse config file: %w", err)
	}
	return out, nil
}
