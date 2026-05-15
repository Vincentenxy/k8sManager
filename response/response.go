package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	SuccessCode           = 0
	FailCode              = -1
	ParamErrorCode        = 400
	UnauthorizedErrorCode = 401
	NotFoundErrorCode     = 404
	ForbiddenErrorCode    = 403
	InternalErrorCode     = 500
)

type Response struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code: SuccessCode,
		Msg:  "success",
		Data: data,
	})
}

func SuccessMsg(c *gin.Context, msg string, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code: SuccessCode,
		Msg:  msg,
		Data: data,
	})
}

func Ok(c *gin.Context) {
	Success(c, nil)
}

func Fail(c *gin.Context, code int, msg string) {
	c.JSON(http.StatusOK, Response{
		Code: code,
		Msg:  msg,
		Data: nil,
	})
}

func FailMsg(c *gin.Context, msg string) {
	Fail(c, FailCode, msg)
}

func ParamError(c *gin.Context, msg string) {
	Fail(c, ParamErrorCode, msg)
}

func Unauthorized(c *gin.Context) {
	Fail(c, UnauthorizedErrorCode, "unauthorized, please login")
}

func Forbidden(c *gin.Context) {
	Fail(c, ForbiddenErrorCode, "forbidden")
}

func NotFound(c *gin.Context) {
	Fail(c, NotFoundErrorCode, "not found")
}

func ServerError(c *gin.Context, msg string) {
	Fail(c, InternalErrorCode, msg)
}
