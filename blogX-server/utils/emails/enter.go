package emails

import "github.com/gin-gonic/gin"

type EmailStoreInfo struct {
	Email string
	Code  string
}

func GetEmail(c *gin.Context) string {
	e, _ := c.Get("email")
	return e.(string)
}
