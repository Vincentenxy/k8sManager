package controller

import (
	"k8sManger/response"

	"github.com/gin-gonic/gin"
)

func Healthy(c *gin.Context) {
	response.Ok(c)
}
