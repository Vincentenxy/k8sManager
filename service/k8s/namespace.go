package k8s

import (
	"context"
	"k8sManger/internal/config"
	"k8sManger/response"

	"github.com/gin-gonic/gin"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	corev1 "k8s.io/api/core/v1"
)

type nsRequest struct {
	ClusterId string `json:"clusterId" binding:"required"`
}

func ListNs(c *gin.Context) {

	var req nsRequest
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		response.ParamError(c, "parameter error "+err.Error())
		return
	}

	client, err := config.GetClientByClusterId(req.ClusterId)
	if err != nil {
		response.FailMsg(c, "cluster not func")
		return
	}

	nsList, err := client.CoreV1().Namespaces().List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		response.FailMsg(c, "list namespace error: "+err.Error())
		return
	}

	var nsNameList []string
	for _, ns := range nsList.Items {
		nsNameList = append(nsNameList, ns.Name)
	}

	response.Success(c, nsNameList)
}

type nsOptRequest struct {
	nsRequest
	Namespace string `json:"namespace" binding:"required"`
}

func CreateNs(c *gin.Context) {
	var req nsOptRequest
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		response.ParamError(c, "parameter error "+err.Error())
		return
	}

	if req.ClusterId == "" || req.Namespace == "" {
		response.ParamError(c, "namespace is required")
		return
	}

	client, err := config.GetClientByClusterId(req.ClusterId)
	if err != nil {
		response.FailMsg(c, "cluster not func")
		return
	}

	_, err = client.CoreV1().Namespaces().Create(
		context.Background(),
		&corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{
				Name: req.Namespace,
				Labels: map[string]string{
					"managed-by": "k8sManager",
					"cluster-id": req.ClusterId,
				},
			},
		},
		metav1.CreateOptions{},
	)

	if err != nil {
		if errors.IsAlreadyExists(err) {
			response.Success(c, "namespace was already exists")
			return
		}
		response.FailMsg(c, "create namespace failed ,err info: "+err.Error())
		return
	}

	response.Success(c, nil)

}

func DeleteNs(c *gin.Context) {
	var req nsOptRequest
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		response.ParamError(c, "parameter error "+err.Error())
		return
	}

	// 获取k8s client
	client, err := config.GetClientByClusterId(req.ClusterId)
	if err != nil {
		response.FailMsg(c, "cluster not func")
		return
	}

	err = client.CoreV1().Namespaces().Delete(
		context.Background(),
		req.Namespace,
		metav1.DeleteOptions{},
	)

	if err != nil {
		if errors.IsNotFound(err) {
			response.Success(c, "namespace does not exist")
			return
		}
		response.FailMsg(c, "delete namespace failed, err info: "+err.Error())
		return
	}

	response.Success(c, "namespace deleted successfully")
}

// NsInfo 查询命名空间详情（已实现）
func NsInfo(c *gin.Context) {
	var req nsOptRequest
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		response.ParamError(c, "parameter error "+err.Error())
		return
	}

	// 获取k8s client
	client, err := config.GetClientByClusterId(req.ClusterId)
	if err != nil {
		response.FailMsg(c, "cluster not func")
		return
	}

	// 查询详情
	ns, err := client.CoreV1().Namespaces().Get(
		context.Background(),
		req.Namespace,
		metav1.GetOptions{},
	)

	if err != nil {
		if errors.IsNotFound(err) {
			response.FailMsg(c, "namespace not found")
			return
		}
		response.FailMsg(c, "get namespace info failed, err info: "+err.Error())
		return
	}

	// 组装返回信息（可根据需要扩展字段）
	info := gin.H{
		"name":        ns.Name,
		"status":      ns.Status.Phase,
		"labels":      ns.Labels,
		"annotations": ns.Annotations,
		"created":     ns.CreationTimestamp.Format("2006-01-02 15:04:05"),
	}

	response.Success(c, info)
}
