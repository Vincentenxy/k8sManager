package k8s

import (
	"context"
	"k8sManger/internal/config"
	"k8sManger/response"

	"github.com/gin-gonic/gin"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type NodeRequest struct {
	ClusterId string `json:"clusterId" binding:"required"`
}

func LoadClusterNodes(c *gin.Context) {

	var req NodeRequest
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		response.ParamError(c, "parameter error "+err.Error())
		return
	}

	if req.ClusterId == "" {
		response.ParamError(c, "[clusterId] is empty")
		return
	}

	client, err := config.GetClientByClusterId(req.ClusterId)
	if err != nil {
		response.Fail(c, response.FailCode, err.Error())
		return
	}

	nodes, err := client.CoreV1().Nodes().List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		response.Fail(c, response.FailCode, "获取节点失败")
		return
	}

	type NodeItem struct {
		Name   string `json:name`
		Status string `json:status`
	}
	var list []NodeItem
	for _, node := range nodes.Items {
		status := "Unknown"
		for _, condition := range node.Status.Conditions {
			if condition.Type == "Ready" {
				if condition.Status == "True" {
					status = "Ready"
				} else {
					status = "NotReady"
				}
			}
		}
		list = append(list, NodeItem{
			Name:   node.Name,
			Status: status,
		})
	}

	response.Success(c, list)
}
