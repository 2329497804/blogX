package user_api

import (
	"github.com/2329497804/blogX-server/common/res"
	"github.com/2329497804/blogX-server/global"
	"github.com/2329497804/blogX-server/models"
	"github.com/2329497804/blogX-server/utils/emails"
	"github.com/2329497804/blogX-server/utils/pwd"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type ResetPWDRequest struct {
	PWD string `json:"pwd" binding:"required"`
}

func (UserApi) ResetPWDView(c *gin.Context) {
	var req ResetPWDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		res.FailWithError(err, c)
		return
	}
	if !global.Config.Site.Login.EmailLogin {
		res.FailWithMsg("站点未启用邮箱注册", c)
	}

	email := emails.GetEmail(c)
	var u models.UserModel
	if err := global.DB.Take(&u, "email = ?", email).Error; err != nil {
		res.FailWithMsg("用户不存在", c)
		return
	}
	hashPWD, err := pwd.GenerateFromPWD(req.PWD)
	if err != nil {
		logrus.Errorf("生成密码哈希失败: %s", err)
		res.FailWithMsg("重置密码失败", c)
		return
	}
	if err = global.DB.Model(&u).Update("password", hashPWD).Error; err != nil {
		logrus.Errorf("更改密码失败: %s", err)
		res.FailWithMsg("重置密码失败", c)
		return
	}

	res.OKWithMsg("重置密码成功", c)

}
