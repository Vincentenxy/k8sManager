package k8s

import (
	"k8sManger/service/helm"

	"github.com/gin-gonic/gin"
)

type DeploymentOpt struct {
	App
	AppManager
}

func InstallDeployment(c *gin.Context) {
	helm.HelmInstall(c)
	return
}
