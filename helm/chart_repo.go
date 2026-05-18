package helm

import (
	"k8sManger/internal/config"

	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/cli-runtime/pkg/genericclioptions"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/discovery/cached/memory"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/restmapper"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/clientcmd/api"
)

type SimpleRESTClientGetter struct {
	restConfig *rest.Config
}

func NewSimpleRESTClientGetter(cfg *rest.Config) genericclioptions.RESTClientGetter {
	return &SimpleRESTClientGetter{restConfig: cfg}
}

func (s *SimpleRESTClientGetter) ToRESTConfig() (*rest.Config, error) {
	return s.restConfig, nil
}

func (s *SimpleRESTClientGetter) ToDiscoveryClient() (discovery.CachedDiscoveryInterface, error) {
	dc, err := discovery.NewDiscoveryClientForConfig(s.restConfig)
	if err != nil {
		return nil, err
	}
	return memory.NewMemCacheClient(dc), nil
}

func (s *SimpleRESTClientGetter) ToRESTMapper() (meta.RESTMapper, error) {
	dc, err := s.ToDiscoveryClient()
	if err != nil {
		return nil, err
	}
	return restmapper.NewDeferredDiscoveryRESTMapper(dc), nil
}

func (s *SimpleRESTClientGetter) ToRawKubeConfigLoader() clientcmd.ClientConfig {
	return clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
		clientcmd.NewDefaultClientConfigLoadingRules(),
		&clientcmd.ConfigOverrides{},
	)
}

func (s *SimpleRESTClientGetter) ToRawConfig() (api.Config, error) {
	return s.ToRawKubeConfigLoader().RawConfig()
}

func GetRepoConfig(name string) *config.Repo {
	for _, repo := range config.GlobalConfig.ChartRepo {
		if repo.Name == name {
			return &repo
		}
	}
	return nil
}
