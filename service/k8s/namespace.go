package k8s

import (
	"context"
	"k8sManger/response"

	"github.com/gin-gonic/gin"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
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

	client, err := GetClientByClusterId(req.ClusterId)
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

}

func DeleteNs(c *gin.Context) {
	var req nsOptRequest
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		response.ParamError(c, "parameter error "+err.Error())
		return
	}

}

func NsInfo(c *gin.Context) {
	var req nsOptRequest
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		response.ParamError(c, "parameter error "+err.Error())
		return
	}

}
