package k8s

import (
	"fmt"
	"k8sManger/internal/config"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

var clusterMap map[string]*kubernetes.Clientset

// InitK8sClient all clients
func InitK8sClient(k8sConfig *config.K8sConfig) {
	clusterMap = make(map[string]*kubernetes.Clientset)
	for _, c := range k8sConfig.ClusterList {
		client, err := NewK8sClientByToken(&c)
		if err != nil {
			fmt.Printf("集群 %s 初始化失败: %v\n", c.ID, err)
			continue
		}
		clusterMap[c.ID] = client
	}
}

func NewK8sClientByToken(cluster *config.Cluster) (*kubernetes.Clientset, error) {
	restConfig := &rest.Config{
		Host:        cluster.URL,
		BearerToken: cluster.Token,
		TLSClientConfig: rest.TLSClientConfig{
			Insecure: true,
		},
	}
	client, err := kubernetes.NewForConfig(restConfig)
	if err != nil {
		return nil, err
	}
	return client, nil
}
