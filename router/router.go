package router

import (
	"k8sManger/controller"
	"k8sManger/service/k8s"
	"net/http"

	"github.com/gin-gonic/gin"
)

// InitRouter 初始化路由入口
func InitRouter() *gin.Engine {
	r := gin.Default()
	LoadApiRoutes(r)
	return r
}

// LoadApiRoutes biz router
func LoadApiRoutes(r *gin.Engine) {

	pri := r.Group("/api")
	{
		v1 := pri.Group("/v1")
		{
			cluster := v1.Group("/cluster")
			{
				cluster.POST("/nodes", k8s.LoadClusterNodes)
			}

			ns := v1.Group("/ns")
			{
				ns.POST("/list", k8s.ListNs)
				ns.POST("/create", k8s.CreateNs)
				ns.POST("/delete", k8s.DeleteNs)
				ns.POST("/info", k8s.NsInfo)
			}

			deployment := v1.Group("/deployment")
			{
				deployment.POST("/install", k8s.InstallDeployment)
			}
		}
	}

	pub := r.Group("/api/pub")
	{
		v1 := pub.Group("/v1")
		{
			v1.GET("/health", controller.Healthy)

		}

		// CMDB 相关接口
		pub.GET("/cmdb/assets", GetCmdbAssets)
		pub.POST("/cmdb/assets", CreateCmdbAsset)

		// Serverless 任务相关
		pub.GET("/serverless/tasks", GetServerlessTasks)
		pub.POST("/serverless/tasks", CreateServerlessTask)
	}
}

// ========== 下面是示例接口函数 ==========
func GetCmdbAssets(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": "CMDB 资产列表",
	})
}

func CreateCmdbAsset(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": "创建 CMDB 资产成功",
	})
}

func GetServerlessTasks(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": "Serverless 任务列表",
	})
}

func CreateServerlessTask(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": "创建 Serverless 任务成功",
	})
}
