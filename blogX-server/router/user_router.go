package router

import (
	"github.com/2329497804/blogX-server/api"
	"github.com/2329497804/blogX-server/api/user_api"
	"github.com/2329497804/blogX-server/middleware"
	"github.com/gin-gonic/gin"
)

func UserRouter(r *gin.RouterGroup) {
	r = r.Group("/user")

	app := api.App.UserApi

	r.PUT("", middleware.AuthMiddleware, app.UserInfoUpdateView)
	r.PUT("/admin", middleware.AdminMiddleware, app.AdminUserInfoUpdateView)
	r.POST("/login", middleware.CaptchaMiddleware, middleware.BindJsonMiddleware[user_api.PWDLoginRequest], app.PWDLoginApi)
	r.GET("/login", middleware.AuthMiddleware, app.UserLoginListView)
	r.GET("/detail", middleware.AuthMiddleware, app.UserDetailView)
	r.GET("/base", app.UserBaseInfoView)
	r.PUT("pwd", middleware.AuthMiddleware, app.UpdatePWDView)
	r.PUT("pwd/reset", middleware.EmailMiddleWare, app.ResetPWDView)

	er := r.Group("/email")
	er.POST("/send", middleware.CaptchaMiddleware, app.SendEmailView)
	er.POST("", middleware.EmailMiddleWare, app.RegisterUserEmailView)
	er.PUT("/link", middleware.AuthMiddleware, middleware.EmailMiddleWare, app.UserLinkEmailView)
}
