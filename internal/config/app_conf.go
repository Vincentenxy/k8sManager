package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

var GlobalConfig *AppConfig

type AppConfig struct {
	Server    ServerConfig `yaml:"server"`
	K8s       K8sConfig    `yaml:"k8s"`
	ChartRepo []Repo       `yaml:"chart_repo"`
}

type ServerConfig struct {
	Port int `yaml:"port"`
}

type Repo struct {
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
}

type K8sConfig struct {
	ClusterList []Cluster `yaml:"cluster_list"`
}

type Cluster struct {
	ID    string `yaml:"id"`
	URL   string `yaml:"url"`
	Token string `yaml:"token"`
}

type ChartRepo struct {
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
}

func Load() error {
	configPath := filepath.Join("config", "app.yaml")

	data, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}

	var cfg AppConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return err
	}

	GlobalConfig = &cfg
	return nil
}
