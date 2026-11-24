package middleware

import (
	"github.com/2329497804/blogX-server/common/res"
	"github.com/gin-gonic/gin"
)

func BindJsonMiddleware[T any](c *gin.Context) {
	var req T
	err := c.ShouldBindJSON(&req)
	if err != nil {
		res.FailWithError(err, c)
		c.Abort()
		return
	}
	c.Set("req", req)
	return
}

func BindQueryMiddleware[T any](c *gin.Context) {
	var req T
	err := c.ShouldBindQuery(&req)
	if err != nil {
		res.FailWithError(err, c)
		c.Abort()
		return
	}
	c.Set("req", req)
	return
}

func GetBindReq[T any](c *gin.Context) (req T) {
	return c.MustGet("req").(T)
}
