package k8s

import (
	"fmt"
	"k8sManger/internal/config"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

type ClusterClient struct {
	Client     *kubernetes.Clientset
	RestConfig *rest.Config
}

var ClusterMap map[string]*ClusterClient

// InitK8sClient all clients
func InitK8sClient(k8sConfig *config.K8sConfig) {
	ClusterMap = make(map[string]*ClusterClient)
	for _, c := range k8sConfig.ClusterList {
		client, restConfig, err := NewK8sClientByToken(&c)
		if err != nil {
			fmt.Printf("集群 %s 初始化失败: %v\n", c.ID, err)
			continue
		}
		ClusterMap[c.ID] = &ClusterClient{
			Client:     client,
			RestConfig: restConfig,
		}
	}
}

func NewK8sClientByToken(cluster *config.Cluster) (*kubernetes.Clientset, *rest.Config, error) {
	restConfig := &rest.Config{
		Host:        cluster.URL,
		BearerToken: cluster.Token,
		TLSClientConfig: rest.TLSClientConfig{
			Insecure: true,
		},
	}

	client, err := kubernetes.NewForConfig(restConfig)
	if err != nil {
		return nil, nil, err
	}

	return client, restConfig, nil
}

func GetRestConfigByClusterId(clusterId string) (*rest.Config, error) {
	cc, ok := ClusterMap[clusterId]
	if !ok {
		return nil, fmt.Errorf("cluster %s not found", clusterId)
	}
	return cc.RestConfig, nil
}

func GetClientByClusterId(clusterId string) (*kubernetes.Clientset, error) {
	cc, ok := ClusterMap[clusterId]
	if !ok {
		return nil, fmt.Errorf("cluster %s not found", clusterId)
	}
	return cc.Client, nil
}
