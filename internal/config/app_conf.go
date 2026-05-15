package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

var GlobalConfig *AppConfig

type AppConfig struct {
	Server ServerConfig `yaml:"server"`
	K8s    K8sConfig    `yaml:"k8s"`
}

type ServerConfig struct {
	Port int `yaml:"port"`
}

type K8sConfig struct {
	ClusterList []Cluster `yaml:"cluster_list"`
}

type Cluster struct {
	ID    string `yaml:"id"`
	URL   string `yaml:"url"`
	Token string `yaml:"token"`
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

func GetClusterById(id string) *Cluster {
	for _, c := range GlobalConfig.K8s.ClusterList {
		if c.ID == id {
			return &c
		}
	}
	return nil
}
