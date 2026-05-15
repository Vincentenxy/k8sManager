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

// LoadApiRoutes 业务路由
func LoadApiRoutes(r *gin.Engine) {
	// 接口分组 /api/v1
	pub := r.Group("/api/pub")
	{

		v1 := pub.Group("/v1")
		{
			v1.GET("/health", controller.Healthy)
			cluster := v1.Group("/cluster")
			{
				cluster.POST("/list", k8s.LoadClusterNodes)
			}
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
