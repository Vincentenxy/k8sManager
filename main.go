package main

import (
	"fmt"
	"k8sManger/internal/config"
	"k8sManger/router"
	"k8sManger/service/k8s"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

func NewK8sClientByToken(config *config.Cluster) (*kubernetes.Clientset, error) {
	conf := &rest.Config{
		Host:        config.URL,
		BearerToken: config.Token,
		TLSClientConfig: rest.TLSClientConfig{
			Insecure: true,
		},
	}

	// 创建客户端
	return kubernetes.NewForConfig(conf)
}

func main() {

	// load conf
	if err := config.Load(); err != nil {
		panic(fmt.Sprintf("load config failed: %v", err))
	}

	// init k8s client
	k8s.InitK8sClient(&config.GlobalConfig.K8s)

	//clusterMap := make(map[string]*kubernetes.Clientset)
	//for _, c := range config.GlobalConfig.K8s.ClusterList {
	//	client, _ := NewK8sClientByToken(&c)
	//	clusterMap[c.ID] = client
	//}
	//
	//testK8s := clusterMap["test"]
	//
	//nodes, err := testK8s.CoreV1().Nodes().List(context.TODO(), metav1.ListOptions{})
	//if err != nil {
	//	fmt.Println("获取 Node 失败:", err)
	//} else {
	//	fmt.Printf("共 %d 个 Node:\n", len(nodes.Items))
	//	for _, node := range nodes.Items {
	//		fmt.Printf("  - %s\n", node.Name)
	//	}
	//}

	r := router.InitRouter()

	err := r.Run(fmt.Sprintf(":%d", config.GlobalConfig.Server.Port))
	if err != nil {
		panic(fmt.Sprintf("start server failed: %v", err))
	}

	// 定义一个量化回测 Job
	//job := &batchv1.Job{
	//	ObjectMeta: metav1.ObjectMeta{
	//		Name: "quant-backtest-job-go",
	//	},
	//	Spec: batchv1.JobSpec{
	//		Template: corev1.PodTemplateSpec{
	//			Spec: corev1.PodSpec{
	//				RestartPolicy: "OnFailure",
	//				Containers: []corev1.Container{
	//					{
	//						Name:    "quant",
	//						Image:   "python:3.10-slim",
	//						Command: []string{"python", "-c", "print('量化回测任务运行...')"},
	//					},
	//				},
	//			},
	//		},
	//	},
	//}
	//// 创建 Job
	//_, err := clientset.BatchV1().Jobs("default").Create(
	//	context.TODO(), job, metav1.CreateOptions{})
	//
	//if err != nil {
	//	fmt.Println("创建失败:", err)
	//} else {
	//	fmt.Println("量化任务提交成功！")
	//}
}
