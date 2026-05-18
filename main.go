package main

import (
	"fmt"
	"k8sManger/internal/config"
	"k8sManger/router"
	"k8sManger/service/k8s"
	"os"
)

func main() {

	os.Setenv("HTTP_PROXY", "http://127.0.0.1:7890")
	os.Setenv("HTTPS_PROXY", "http://127.0.0.1:7890")
	os.Setenv("NO_PROXY", "localhost,127.0.0.1")

	// load conf
	if err := config.Load(); err != nil {
		panic(fmt.Sprintf("load config failed: %v", err))
	}

	// init k8s client
	k8s.InitK8sClient(&config.GlobalConfig.K8s)

	// init router
	r := router.InitRouter()

	//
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
