package k8s

import "context"

type App struct {
	ClusterId   string `json:"clusterId"`
	ReleaseName string `yaml:"releaseName"`
	RepoName    string `yaml:"repoName"`

	Chart     string                 `yaml:"chart"`
	Version   string                 `yaml:"version"`
	Namespace string                 `yaml:"namespace"`
	Values    map[string]interface{} `yaml:"values"`

	CreateNamespace bool `yaml:"createNamespace"`
	Wait            bool `yaml:"wait"`
}

type AppStatus struct {
	ReleaseName string `json:"releaseName"`
	Namespace   string `json:"namespace"`
	Status      string `json:"status"` // deployed / failed / uninstalled / pending
	Version     string `json:"version"`
	Chart       string `json:"chart"`
	Info        string `json:"info,omitempty"`
}

type AppManager interface {
	Install(ctx context.Context, req *App) error

	Uninstall(ctx context.Context, req *App) error

	Scale(ctx context.Context, req *App) error

	GetStatus(ctx context.Context, req *App) (*AppStatus, error)
}
